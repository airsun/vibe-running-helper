package model

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	maxSupportCues  = 3
	maxCautionCues  = 3
	maxImpactCues   = 2
	maxRecoveryCues = 1
	maxActionCues   = 3
)

func NewServiceExplanation(svc ServiceRecord) *ServiceExplanation {
	explanation := BuildServiceExplanation(svc)
	return &explanation
}

func BuildServiceExplanation(svc ServiceRecord) ServiceExplanation {
	explanation := ServiceExplanation{
		Summary:  serviceExplanationSummary(svc),
		RawCount: len(svc.Evidence),
	}
	explanation.Supports = capCues(serviceSupportCues(svc), maxSupportCues)
	explanation.Cautions = capCues(serviceCautionCues(svc), maxCautionCues)
	explanation.Impact = capCues(serviceImpactCues(svc), maxImpactCues)
	explanation.Recovery = capCues(serviceRecoveryCues(svc), maxRecoveryCues)
	explanation.Actions = capActions(serviceActionCues(svc, len(explanation.Cautions)), maxActionCues)
	return explanation
}

func NewStopTargetExplanation(target StopTarget) *ServiceExplanation {
	explanation := BuildStopTargetExplanation(target)
	return &explanation
}

func BuildStopTargetExplanation(target StopTarget) ServiceExplanation {
	explanation := ServiceExplanation{
		Summary: stopTargetSummary(target),
		Impact:  capCues(stopTargetImpactCues(target), maxImpactCues),
	}
	explanation.Cautions = capCues(stopTargetCautionCues(target), maxCautionCues)
	explanation.Recovery = capCues(stopTargetRecoveryCues(target), maxRecoveryCues)
	explanation.Actions = capActions([]ActionCue{{
		ID:       "confirm-plan",
		Label:    "Review plan before execution",
		Severity: CueSeverityReview,
	}}, maxActionCues)
	return explanation
}

func serviceExplanationSummary(svc ServiceRecord) string {
	switch svc.Classification {
	case ClassificationDevelopment:
		return "likely dev service"
	case ClassificationWarn:
		return "dev service needs review"
	case ClassificationProtected:
		return "protected listener"
	case ClassificationSelf:
		return "self-protected listener"
	default:
		return "unknown listener"
	}
}

func serviceSupportCues(svc ServiceRecord) []EvidenceCue {
	var cues []EvidenceCue
	if svc.Project != nil {
		detail := svc.Project.Name
		if svc.Project.RelativeCWD != "" {
			detail += " / " + svc.Project.RelativeCWD
		}
		cues = append(cues, cue(CueSeverityInfo, "Project match", detail, "projectRoot"))
	}
	if len(svc.Ports) > 0 {
		cues = append(cues, cue(CueSeverityInfo, "Listening port", portsSummary(svc.Ports), "ports"))
	}
	if hasLocalBind(svc.Ports) {
		cues = append(cues, cue(CueSeverityInfo, "Local listener", "bound to local development interface", "ports"))
	}
	if hasCommonDevPort(svc.Ports) {
		cues = append(cues, cue(CueSeverityInfo, "Common dev port", strconv.Itoa(svc.PrimaryPort), "ports"))
	}
	if svc.Framework != "" {
		cues = append(cues, cue(CueSeverityInfo, "Framework", svc.Framework, "framework"))
	}
	if svc.Runtime != "" {
		cues = append(cues, cue(CueSeverityInfo, "Runtime", svc.Runtime, "runtime"))
	}
	if svc.LaunchIntent != nil && svc.LaunchIntent.Command != "" {
		cues = append(cues, cue(CueSeverityInfo, "Launch intent", svc.LaunchIntent.Command, "launchIntent"))
	}
	return cues
}

func serviceCautionCues(svc ServiceRecord) []EvidenceCue {
	var cues []EvidenceCue
	switch svc.Classification {
	case ClassificationProtected:
		cues = append(cues, cue(CueSeverityBlocked, "Protected listener", protectedDetail(svc), "protectedReason"))
	case ClassificationSelf:
		cues = append(cues, cue(CueSeverityBlocked, "Self protected", protectedDetail(svc), "selfProtection"))
	case ClassificationUnknown:
		cues = append(cues, cue(CueSeverityReview, "Unknown service", "not enough evidence to classify as development", "classification"))
	case ClassificationWarn:
		cues = append(cues, cue(CueSeverityReview, "Review required", "development evidence is incomplete or broad", "classification"))
	}
	if hasProcessMetadataWarning(svc) {
		cues = append(cues, cue(CueSeverityReview, "Process metadata limited", "some process fields could not be read", "processMetadata"))
	}
	if svc.Process.PGID == 0 && svc.StopEligible {
		cues = append(cues, cue(CueSeverityReview, "Process group unavailable", "stop plan may target only the listening PID", "pgid"))
	}
	if genericCommand(svc) {
		cues = append(cues, cue(CueSeverityReview, "Generic launch command", commandSummary(svc), "command", "launchIntent"))
	}
	if recoveryUnavailable(svc) && svc.StopEligible {
		cues = append(cues, cue(CueSeverityReview, "Recovery unavailable", recoveryUnavailableReason(svc), "recovery"))
	}
	for _, warning := range svc.Warnings {
		if warning == "" || strings.Contains(strings.ToLower(warning), "process metadata") {
			continue
		}
		cues = append(cues, cue(CueSeverityReview, "Warning", warning, "warning"))
	}
	return cues
}

func serviceImpactCues(svc ServiceRecord) []EvidenceCue {
	var cues []EvidenceCue
	if svc.Process.PGID != 0 && svc.StopEligible {
		cues = append(cues, cue(CueSeverityInfo, "Process group target", fmt.Sprintf("pgid %d", svc.Process.PGID), "pgid"))
	} else if svc.Process.PID != 0 {
		cues = append(cues, cue(CueSeverityInfo, "PID target", fmt.Sprintf("pid %d", svc.Process.PID), "pid"))
	}
	if len(svc.Ports) > 0 {
		cues = append(cues, cue(CueSeverityInfo, "Expected port release", portsSummary(svc.Ports), "ports"))
	}
	if svc.Project != nil {
		cues = append(cues, cue(CueSeverityInfo, "Project scope", svc.Project.Root, "projectRoot"))
	}
	return cues
}

func serviceRecoveryCues(svc ServiceRecord) []EvidenceCue {
	if svc.Recovery != nil && svc.Recovery.Available {
		return []EvidenceCue{cue(CueSeverityInfo, "Recovery command", "cd "+svc.Recovery.CWD+" && "+svc.Recovery.Command, "recovery")}
	}
	return []EvidenceCue{cue(CueSeverityReview, "Recovery unavailable", recoveryUnavailableReason(svc), "recovery")}
}

func serviceActionCues(svc ServiceRecord, cautionCount int) []ActionCue {
	if !svc.StopEligible || svc.Classification == ClassificationProtected || svc.Classification == ClassificationSelf {
		return []ActionCue{
			{ID: "review-only", Label: "Review only", Detail: "not eligible for default stop", Severity: CueSeverityBlocked},
			{ID: "open-detail", Label: "Open raw evidence", Severity: CueSeverityInfo},
		}
	}
	actions := []ActionCue{{
		ID:       "preview-stop",
		Label:    "Preview stop plan",
		Severity: CueSeverityReview,
	}}
	if cautionCount > 0 {
		actions = append(actions, ActionCue{ID: "open-detail", Label: "Open raw evidence", Severity: CueSeverityInfo})
	} else {
		actions = append(actions, ActionCue{ID: "stop", Label: "Stop after preview", Severity: CueSeverityInfo})
	}
	return actions
}

func stopTargetSummary(target StopTarget) string {
	if target.TargetKind == "process-group" {
		return "stop plan targets process group"
	}
	return "stop plan targets pid"
}

func stopTargetImpactCues(target StopTarget) []EvidenceCue {
	var cues []EvidenceCue
	if target.TargetKind == "process-group" && target.PGID != 0 {
		cues = append(cues, cue(CueSeverityInfo, "Process group target", fmt.Sprintf("pgid %d", target.PGID), "pgid"))
	} else if target.PID != 0 {
		cues = append(cues, cue(CueSeverityInfo, "PID target", fmt.Sprintf("pid %d", target.PID), "pid"))
	}
	if len(target.PortsExpected) > 0 {
		cues = append(cues, cue(CueSeverityInfo, "Expected port release", portsSummary(target.PortsExpected), "ports"))
	}
	if target.ProjectRoot != "" {
		cues = append(cues, cue(CueSeverityInfo, "Project scope", target.ProjectRoot, "projectRoot"))
	}
	return cues
}

func stopTargetCautionCues(target StopTarget) []EvidenceCue {
	var cues []EvidenceCue
	if target.TargetKind == "pid" {
		cues = append(cues, cue(CueSeverityReview, "PID-only stop boundary", "process group was unavailable or not selected", "pid", "pgid"))
	}
	if target.Recovery == nil || !target.Recovery.Available {
		cues = append(cues, cue(CueSeverityReview, "Recovery unavailable", targetRecoveryReason(target), "recovery"))
	}
	for _, warning := range target.Warnings {
		if warning == "" {
			continue
		}
		cues = append(cues, cue(CueSeverityReview, "Warning", warning, "warning"))
	}
	return cues
}

func stopTargetRecoveryCues(target StopTarget) []EvidenceCue {
	if target.Recovery != nil && target.Recovery.Available {
		return []EvidenceCue{cue(CueSeverityInfo, "Recovery command", "cd "+target.Recovery.CWD+" && "+target.Recovery.Command, "recovery")}
	}
	return []EvidenceCue{cue(CueSeverityReview, "Recovery unavailable", targetRecoveryReason(target), "recovery")}
}

func cue(severity CueSeverity, label, detail string, keys ...string) EvidenceCue {
	return EvidenceCue{Severity: severity, Label: label, Detail: detail, SourceKeys: keys}
}

func capCues(cues []EvidenceCue, max int) []EvidenceCue {
	if len(cues) <= max {
		return cues
	}
	return cues[:max]
}

func capActions(actions []ActionCue, max int) []ActionCue {
	if len(actions) <= max {
		return actions
	}
	return actions[:max]
}

func hasLocalBind(ports []Port) bool {
	for _, port := range ports {
		if port.Bind == "127.0.0.1" || port.Bind == "::1" || port.Bind == "localhost" {
			return true
		}
	}
	return false
}

func hasCommonDevPort(ports []Port) bool {
	for _, port := range ports {
		switch port.Port {
		case 3000, 3001, 3175, 4173, 4174, 4175, 5000, 5173, 5174, 8000, 8080, 8081, 9000:
			return true
		}
	}
	return false
}

func portsSummary(ports []Port) string {
	if len(ports) == 0 {
		return "-"
	}
	parts := make([]string, 0, len(ports))
	for _, port := range ports {
		if port.Raw != "" {
			parts = append(parts, port.Raw)
			continue
		}
		parts = append(parts, fmt.Sprintf("%s:%d", port.Bind, port.Port))
	}
	return strings.Join(parts, ", ")
}

func hasProcessMetadataWarning(svc ServiceRecord) bool {
	for _, warning := range svc.Warnings {
		if strings.Contains(strings.ToLower(warning), "process metadata") {
			return true
		}
	}
	for _, evidence := range svc.Evidence {
		if evidence.Key == "processMetadata" {
			return true
		}
	}
	return false
}

func genericCommand(svc ServiceRecord) bool {
	cmd := strings.TrimSpace(svc.Process.Command)
	if svc.LaunchIntent != nil && svc.LaunchIntent.Command != "" {
		cmd = strings.TrimSpace(svc.LaunchIntent.Command)
	}
	if cmd == "" {
		return true
	}
	fields := strings.Fields(cmd)
	if len(fields) == 0 {
		return true
	}
	base := strings.ToLower(filepath.Base(fields[0]))
	if len(fields) == 1 {
		switch base {
		case "node", "java", "python", "python3", "go", "tsx":
			return true
		}
	}
	if svc.Runtime != "" && strings.EqualFold(cmd, svc.Runtime) {
		return true
	}
	return false
}

func commandSummary(svc ServiceRecord) string {
	if svc.LaunchIntent != nil && svc.LaunchIntent.Command != "" {
		return svc.LaunchIntent.Command
	}
	if svc.Process.Command != "" {
		return svc.Process.Command
	}
	return "command unavailable"
}

func recoveryUnavailable(svc ServiceRecord) bool {
	return svc.Recovery == nil || !svc.Recovery.Available
}

func recoveryUnavailableReason(svc ServiceRecord) string {
	if svc.Recovery != nil && svc.Recovery.Reason != "" {
		return svc.Recovery.Reason
	}
	return "safe restart command unavailable"
}

func targetRecoveryReason(target StopTarget) string {
	if target.Recovery != nil && target.Recovery.Reason != "" {
		return target.Recovery.Reason
	}
	return "safe restart command unavailable"
}

func protectedDetail(svc ServiceRecord) string {
	for _, evidence := range svc.Evidence {
		if evidence.Key == "protectedReason" || evidence.Key == "selfProtection" {
			return evidence.Value
		}
	}
	if len(svc.Warnings) > 0 {
		return svc.Warnings[0]
	}
	return "not eligible for default stop"
}
