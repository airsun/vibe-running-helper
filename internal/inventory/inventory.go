package inventory

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"vibe-running-helper/internal/config"
	"vibe-running-helper/internal/model"
	"vibe-running-helper/internal/project"
	"vibe-running-helper/internal/scanner"
)

func Snapshot(cfg config.Config) (model.InventorySnapshot, error) {
	if len(cfg.Roots) == 0 {
		cfg = config.Default()
	}
	projects, err := project.Discover(cfg.Roots)
	if err != nil {
		return model.InventorySnapshot{}, err
	}
	listeners, err := scanner.ListenTCP()
	if err != nil {
		return model.InventorySnapshot{}, err
	}
	var pids []int
	for _, l := range listeners {
		pids = append(pids, l.PID)
	}
	processes, psErr := scanner.ProcessInfo(pids)
	cwds, _ := scanner.ProcessCWD(pids)
	for _, pid := range pids {
		p := processes[pid]
		if p.PID == 0 {
			p.PID = pid
		}
		if p.CWD == "" {
			p.CWD = cwds[pid]
		}
		processes[pid] = p
	}
	var pgids []int
	for _, p := range processes {
		if p.PGID != 0 {
			pgids = append(pgids, p.PGID)
		}
	}
	groups, _ := scanner.GroupProcessInfo(pgids)
	selfPGID := currentPGID()
	var services []model.ServiceRecord
	for _, l := range listeners {
		proc := processes[l.PID]
		if proc.PID == 0 {
			proc = model.ProcessInfo{PID: l.PID, Command: l.Command}
		}
		if proc.Command == "" {
			proc.Command = l.Command
		}
		group := groups[proc.PGID]
		if len(group) == 0 {
			group = []model.ProcessInfo{proc}
		}
		svc := buildService(l, proc, group, projects, selfPGID)
		if psErr != nil {
			svc.Evidence = append(svc.Evidence, ev(model.EvidenceWarning, "ps", "processMetadata", psErr.Error(), 80, "process enrichment was partially unavailable"))
			svc.Warnings = append(svc.Warnings, "process metadata partially unavailable")
		}
		svc = attachServiceExplanation(svc)
		services = append(services, svc)
	}
	sort.Slice(services, func(i, j int) bool {
		if services[i].Classification != services[j].Classification {
			return services[i].Classification < services[j].Classification
		}
		if services[i].Project != nil && services[j].Project != nil && services[i].Project.Name != services[j].Project.Name {
			return services[i].Project.Name < services[j].Project.Name
		}
		return services[i].PrimaryPort < services[j].PrimaryPort
	})
	for i := range services {
		services[i].Index = i + 1
	}
	projects = project.AttachServices(projects, services)
	snap := model.InventorySnapshot{
		ID:        snapshotID(services),
		ScannedAt: time.Now(),
		Roots:     cfg.Roots,
		Projects:  projects,
		Services:  services,
	}
	return snap, nil
}

func FindService(snap model.InventorySnapshot, selector model.StopSelector) (model.ServiceRecord, bool) {
	for _, svc := range snap.Services {
		if selector.ServiceID != "" && svc.ID == selector.ServiceID {
			return svc, true
		}
		if selector.Index > 0 && svc.Index == selector.Index {
			return svc, true
		}
		if selector.Port > 0 {
			for _, p := range svc.Ports {
				if p.Port == selector.Port {
					return svc, true
				}
			}
		}
	}
	return model.ServiceRecord{}, false
}

func buildService(listener scanner.Listener, proc model.ProcessInfo, group []model.ProcessInfo, projects []model.ProjectRecord, selfPGID int) model.ServiceRecord {
	evidence := []model.EvidenceItem{
		ev(model.EvidenceFact, "lsof", "pid", strconv.Itoa(listener.PID), 100, "owns a listening TCP socket"),
		ev(model.EvidenceFact, "lsof", "ports", portsText(listener.Ports), 100, "listening ports observed by lsof"),
	}
	if proc.CWD != "" {
		evidence = append(evidence, ev(model.EvidenceFact, "lsof", "cwd", proc.CWD, 95, "current working directory"))
	}
	if proc.Command != "" {
		evidence = append(evidence, ev(model.EvidenceFact, "ps", "command", proc.Command, 95, "process command line"))
	}
	if proc.PGID != 0 {
		evidence = append(evidence, ev(model.EvidenceFact, "ps", "pgid", strconv.Itoa(proc.PGID), 95, "process group id"))
	}
	proj := project.Resolve(projects, proc.CWD)
	if proj == nil {
		for _, gp := range group {
			proj = project.Resolve(projects, gp.CWD)
			if proj != nil {
				break
			}
		}
	}
	var projRef *model.ProjectRef
	if proj != nil {
		ref := project.ProjectRef(*proj, proc.CWD)
		projRef = &ref
		evidence = append(evidence, ev(model.EvidenceCorrelatedFact, "project", "projectRoot", proj.Root, 95, "cwd or group cwd is inside a discovered project"))
	}
	runtime := detectRuntime(proc.Command)
	framework := detectFramework(proc.Command, group)
	if runtime != "" {
		evidence = append(evidence, ev(model.EvidenceInference, "classifier", "runtime", runtime, 70, "runtime inferred from command"))
	}
	if framework != "" {
		evidence = append(evidence, ev(model.EvidenceInference, "classifier", "framework", framework, 80, "framework inferred from command or parent chain"))
	}
	intent := inferLaunchIntent(proc, group, proj)
	if intent != nil {
		evidence = append(evidence, ev(model.EvidenceInference, "process-tree", "launchIntent", intent.Command, 80, "launch intent inferred from parent chain"))
		if name, ok := scriptName(intent.Command); ok {
			if manifestPath, exists := packageScriptExists(intent.CWD, proc.CWD, proj, name); exists {
				evidence = append(evidence, ev(model.EvidenceCorrelatedFact, "manifest", "packageScript", name+" in "+manifestPath, 85, "launch intent matches package.json script"))
			}
		}
	}
	recovery := inferRecovery(intent, proc, proj)
	score, class, warnings := classify(proc, group, proj, listener.Ports, framework, selfPGID)
	for _, warning := range warnings {
		evidence = append(evidence, ev(model.EvidenceWarning, "classifier", "warning", warning, 80, warning))
	}
	if class == model.ClassificationSelf {
		warnings = append(warnings, "runtime-helper own process group")
	}
	if reason := protectionReason(proc, class, selfPGID); reason != "" {
		key := "protectedReason"
		if class == model.ClassificationSelf {
			key = "selfProtection"
		}
		evidence = append(evidence, ev(model.EvidenceWarning, "classifier", key, reason, 90, reason))
	}
	if proc.PGID == 0 {
		evidence = append(evidence, ev(model.EvidenceHint, "process", "pgid", "unavailable", 60, "process group unavailable"))
	}
	if proj == nil {
		evidence = append(evidence, ev(model.EvidenceHint, "project", "projectRoot", "unavailable", 60, "project association unavailable"))
	}
	if recovery != nil && !recovery.Available {
		reason := recovery.Reason
		if reason == "" {
			reason = "safe restart command unavailable"
		}
		evidence = append(evidence, ev(model.EvidenceHint, "recovery", "restart", reason, 60, "recovery command unavailable"))
	}
	id := serviceID(projRef, proc, listener.Ports)
	primaryPort := 0
	if len(listener.Ports) > 0 {
		primaryPort = listener.Ports[0].Port
	}
	svc := model.ServiceRecord{
		ID:                 id,
		Identity:           identity(projRef, proc, intent, framework, runtime, primaryPort),
		Runtime:            runtime,
		Framework:          framework,
		Classification:     class,
		Confidence:         score,
		StopEligible:       class == model.ClassificationDevelopment || class == model.ClassificationWarn,
		PrimaryPort:        primaryPort,
		Ports:              listener.Ports,
		Process:            proc,
		Processes:          group,
		Project:            projRef,
		LaunchIntent:       intent,
		Recovery:           recovery,
		Evidence:           evidence,
		Warnings:           warnings,
		CommandFingerprint: fingerprint(proc.Command),
	}
	return attachServiceExplanation(svc)
}

func attachServiceExplanation(svc model.ServiceRecord) model.ServiceRecord {
	svc.Explanation = model.NewServiceExplanation(svc)
	return svc
}

func classify(proc model.ProcessInfo, group []model.ProcessInfo, proj *model.ProjectRecord, ports []model.Port, framework string, selfPGID int) (int, model.Classification, []string) {
	var warnings []string
	cmd := strings.ToLower(proc.Command)
	if proc.PGID != 0 && proc.PGID == selfPGID {
		return 0, model.ClassificationSelf, []string{"self-protected process group"}
	}
	if knownProtectedCommand(cmd) {
		return 0, model.ClassificationProtected, nil
	}
	if strings.Contains(cmd, "/system/library/") || strings.Contains(cmd, "/usr/libexec/") {
		return 0, model.ClassificationProtected, nil
	}
	if strings.Contains(cmd, "/applications/") && proj == nil {
		return 0, model.ClassificationProtected, nil
	}
	if proc.User == "root" || strings.HasPrefix(proc.User, "_") {
		return 0, model.ClassificationProtected, nil
	}
	score := 0
	current, _ := user.Current()
	if current != nil && proc.User == current.Username {
		score += 10
	}
	if proj != nil {
		score += 40
		if proj.HasOpenSpec {
			score += 20
		}
		if proj.HasGit {
			score += 15
		}
	}
	if framework != "" {
		score += 30
	}
	if strings.Contains(cmd, "node_modules/.bin") {
		score += 25
	}
	for _, gp := range group {
		lc := strings.ToLower(gp.Command)
		if strings.Contains(lc, "npm ") || strings.Contains(lc, "pnpm ") || strings.Contains(lc, "yarn ") {
			score += 20
			break
		}
	}
	for _, gp := range group {
		lc := strings.ToLower(gp.Command)
		if strings.Contains(lc, "make ") || strings.Contains(lc, "gradle") || strings.Contains(lc, "mvn ") {
			score += 20
			break
		}
	}
	for _, p := range ports {
		if p.Bind == "127.0.0.1" || p.Bind == "::1" || p.Bind == "*" || p.Bind == "" {
			score += 10
			break
		}
	}
	for _, p := range ports {
		if commonDevPort(p.Port) {
			score += 10
			break
		}
	}
	if len(group) > 5 {
		warnings = append(warnings, fmt.Sprintf("process group has %d processes", len(group)))
	}
	switch {
	case score >= 70:
		return score, model.ClassificationDevelopment, warnings
	case score >= 45:
		return score, model.ClassificationWarn, warnings
	default:
		return score, model.ClassificationUnknown, warnings
	}
}

func detectRuntime(command string) string {
	lc := strings.ToLower(command)
	fields := strings.Fields(lc)
	switch {
	case strings.Contains(lc, "node"):
		return "node"
	case strings.Contains(lc, "python"):
		return "python"
	case strings.Contains(lc, "java"):
		return "java"
	case strings.Contains(lc, "go run") || (len(fields) > 0 && strings.HasSuffix(fields[0], "/go")):
		return "go"
	default:
		return ""
	}
}

func detectFramework(command string, group []model.ProcessInfo) string {
	combined := strings.ToLower(command)
	for _, p := range group {
		combined += " " + strings.ToLower(p.Command)
	}
	patterns := []string{"vite", "next", "astro", "tsx", "nodemon", "uvicorn", "flask", "django", "spring-boot", "http.server"}
	for _, p := range patterns {
		if strings.Contains(combined, p) {
			return p
		}
	}
	return ""
}

func inferLaunchIntent(proc model.ProcessInfo, group []model.ProcessInfo, proj *model.ProjectRecord) *model.LaunchIntent {
	for _, p := range group {
		cmd := strings.TrimSpace(p.Command)
		lc := strings.ToLower(cmd)
		switch {
		case strings.Contains(lc, "npm run "):
			return &model.LaunchIntent{Kind: "npm-script", Command: trimCommand(cmd), CWD: p.CWD}
		case strings.Contains(lc, "pnpm ") && strings.Contains(lc, " run "):
			return &model.LaunchIntent{Kind: "pnpm-script", Command: trimCommand(cmd), CWD: p.CWD}
		case strings.Contains(lc, "yarn ") && strings.Contains(lc, " run "):
			return &model.LaunchIntent{Kind: "yarn-script", Command: trimCommand(cmd), CWD: p.CWD}
		case strings.Contains(lc, "make "):
			return &model.LaunchIntent{Kind: "make-target", Command: trimCommand(cmd), CWD: p.CWD}
		}
	}
	if proc.Command != "" {
		return &model.LaunchIntent{Kind: "command", Command: trimCommand(proc.Command), CWD: proc.CWD}
	}
	return nil
}

func inferRecovery(intent *model.LaunchIntent, proc model.ProcessInfo, proj *model.ProjectRecord) *model.RecoveryHint {
	if intent == nil || intent.Command == "" {
		return &model.RecoveryHint{Available: false, Reason: "launch intent unavailable"}
	}
	lc := strings.ToLower(intent.Command)
	if strings.Contains(lc, "/applications/") || strings.Contains(lc, "/system/library/") || strings.Contains(lc, "/usr/libexec/") {
		return &model.RecoveryHint{Available: false, Reason: "system or desktop app command"}
	}
	if intent.Kind == "command" && proj == nil {
		return &model.RecoveryHint{Available: false, Reason: "command is not associated with a project"}
	}
	if intent.Kind == "command" && len(strings.Fields(intent.Command)) < 2 {
		return &model.RecoveryHint{Available: false, Reason: "launch command is too generic"}
	}
	cwd := intent.CWD
	if cwd == "" {
		cwd = proc.CWD
	}
	if cwd == "" && proj != nil {
		cwd = proj.Root
	}
	if cwd == "" {
		return &model.RecoveryHint{Available: false, Reason: "working directory unavailable"}
	}
	return &model.RecoveryHint{Available: true, CWD: cwd, Command: intent.Command}
}

func identity(proj *model.ProjectRef, proc model.ProcessInfo, intent *model.LaunchIntent, framework, runtime string, primaryPort int) string {
	var parts []string
	if proj != nil {
		parts = append(parts, proj.Name)
		if proj.RelativeCWD != "" {
			parts = append(parts, proj.RelativeCWD)
		}
	}
	if intent != nil && intent.Kind != "command" {
		parts = append(parts, shortIntent(intent.Command))
	}
	if framework != "" {
		parts = append(parts, framework)
	} else if runtime != "" {
		parts = append(parts, runtime)
	} else if proc.Command != "" {
		parts = append(parts, filepath.Base(strings.Fields(proc.Command)[0]))
	}
	if primaryPort != 0 {
		parts = append(parts, strconv.Itoa(primaryPort))
	}
	if len(parts) == 0 {
		return fmt.Sprintf("pid %d", proc.PID)
	}
	return strings.Join(parts, " / ")
}

func serviceID(proj *model.ProjectRef, proc model.ProcessInfo, ports []model.Port) string {
	base := fmt.Sprintf("%d:%d:%s", proc.PGID, proc.PID, proc.Command)
	if proj != nil {
		base = proj.Root + ":" + base
	}
	if len(ports) > 0 {
		base += fmt.Sprintf(":%d", ports[0].Port)
	}
	return fingerprint(base)[:12]
}

func snapshotID(services []model.ServiceRecord) string {
	var parts []string
	for _, svc := range services {
		parts = append(parts, svc.ID)
	}
	sort.Strings(parts)
	return fingerprint(strings.Join(parts, "|"))[:12]
}

func fingerprint(value string) string {
	sum := sha1.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

func currentPGID() int {
	pid := currentPID()
	info, err := scanner.ProcessInfo([]int{pid})
	if err != nil {
		return 0
	}
	return info[pid].PGID
}

func portsText(ports []model.Port) string {
	var parts []string
	for _, p := range ports {
		parts = append(parts, p.Raw)
	}
	return strings.Join(parts, ",")
}

func trimCommand(cmd string) string {
	fields := strings.Fields(cmd)
	if len(fields) > 8 {
		return strings.Join(fields[:8], " ") + " ..."
	}
	return cmd
}

func shortIntent(cmd string) string {
	fields := strings.Fields(cmd)
	for i := 0; i < len(fields)-1; i++ {
		if fields[i] == "run" {
			return strings.Join(fields[max(0, i-1):min(len(fields), i+2)], " ")
		}
	}
	if len(fields) > 3 {
		return strings.Join(fields[:3], " ")
	}
	return cmd
}

func scriptName(cmd string) (string, bool) {
	fields := strings.Fields(cmd)
	for i := 0; i < len(fields)-1; i++ {
		if fields[i] == "run" {
			return strings.Trim(fields[i+1], `"'`), true
		}
	}
	if len(fields) >= 3 && (fields[0] == "npm" || strings.HasSuffix(fields[0], "/npm")) {
		return strings.Trim(fields[2], `"'`), true
	}
	return "", false
}

func packageScriptExists(intentCWD, procCWD string, proj *model.ProjectRecord, script string) (string, bool) {
	var dirs []string
	for _, dir := range []string{intentCWD, procCWD} {
		if dir != "" {
			dirs = append(dirs, dir)
		}
	}
	if proj != nil {
		dirs = append(dirs, proj.Root)
	}
	seen := map[string]bool{}
	for _, dir := range dirs {
		if seen[dir] {
			continue
		}
		seen[dir] = true
		path := filepath.Join(dir, "package.json")
		if hasPackageScript(path, script) {
			return path, true
		}
	}
	return "", false
}

func hasPackageScript(path, script string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return false
	}
	_, ok := pkg.Scripts[script]
	return ok
}

func commonDevPort(port int) bool {
	switch port {
	case 3000, 3001, 3175, 4173, 4174, 4175, 5000, 5173, 5174, 8000, 8080, 8081, 9000:
		return true
	default:
		return false
	}
}

func knownProtectedCommand(command string) bool {
	if command == "" {
		return false
	}
	fields := strings.Fields(command)
	name := command
	if len(fields) > 0 {
		name = filepath.Base(fields[0])
	}
	name = strings.ToLower(name)
	switch name {
	case "controlcenter", "dingtalk", "datagrip", "tabby", "rapportd", "cc-switch",
		"spdb_inputcontrol", "spdb_signcontrol", "spdb_certcontrol":
		return true
	default:
		return false
	}
}

func protectionReason(proc model.ProcessInfo, class model.Classification, selfPGID int) string {
	if class == model.ClassificationSelf {
		return "self-protected process group"
	}
	if class != model.ClassificationProtected {
		return ""
	}
	cmd := strings.ToLower(proc.Command)
	switch {
	case knownProtectedCommand(cmd):
		return "known protected command"
	case strings.Contains(cmd, "/system/library/") || strings.Contains(cmd, "/usr/libexec/"):
		return "system path"
	case strings.Contains(cmd, "/applications/"):
		return "application process without project"
	case proc.User == "root":
		return "root owner"
	case strings.HasPrefix(proc.User, "_"):
		return "system owner"
	case proc.PGID != 0 && proc.PGID == selfPGID:
		return "self-protected process group"
	default:
		return "protected by classifier"
	}
}

func ev(kind model.EvidenceKind, source, key, value string, confidence int, explanation string) model.EvidenceItem {
	return model.EvidenceItem{Kind: kind, Source: source, Key: key, Value: value, Confidence: confidence, Explanation: explanation}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
