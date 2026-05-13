package project

import (
	"crypto/sha1"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"vibe-running-helper/internal/model"
)

func Discover(roots []string) ([]model.ProjectRecord, error) {
	var projects []model.ProjectRecord
	seen := map[string]bool{}
	for _, root := range roots {
		if root == "" {
			continue
		}
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if !d.IsDir() {
				return nil
			}
			name := d.Name()
			if shouldSkipDir(name) && path != root {
				return filepath.SkipDir
			}
			hasGit := dirExists(filepath.Join(path, ".git"))
			hasOpenSpec := dirExists(filepath.Join(path, "openspec"))
			hasClaude := dirExists(filepath.Join(path, ".claude"))
			hasCodex := dirExists(filepath.Join(path, ".codex"))
			if !hasGit && !hasOpenSpec && !hasClaude && !hasCodex {
				return nil
			}
			if seen[path] {
				return filepath.SkipDir
			}
			seen[path] = true
			rec := model.ProjectRecord{
				ID:             stableID(path),
				Name:           filepath.Base(path),
				Root:           path,
				WorkspaceGroup: workspaceGroup(root, path),
				HasGit:         hasGit,
				HasOpenSpec:    hasOpenSpec,
				HasClaude:      hasClaude,
				HasCodex:       hasCodex,
				OpenSpec:       summarizeOpenSpec(path, hasOpenSpec),
			}
			if hasClaude {
				rec.MetadataSources = append(rec.MetadataSources, ".claude")
			}
			if hasCodex {
				rec.MetadataSources = append(rec.MetadataSources, ".codex")
			}
			projects = append(projects, rec)
			return filepath.SkipDir
		})
		if err != nil {
			return projects, err
		}
	}
	sort.Slice(projects, func(i, j int) bool {
		return projects[i].Root < projects[j].Root
	})
	return projects, nil
}

func Resolve(projects []model.ProjectRecord, path string) *model.ProjectRecord {
	if path == "" {
		return nil
	}
	var best *model.ProjectRecord
	for i := range projects {
		root := projects[i].Root
		if path == root || strings.HasPrefix(path, root+string(filepath.Separator)) {
			if best == nil || len(root) > len(best.Root) {
				best = &projects[i]
			}
		}
	}
	return best
}

func ProjectRef(p model.ProjectRecord, cwd string) model.ProjectRef {
	ref := model.ProjectRef{
		ID:             p.ID,
		Name:           p.Name,
		Root:           p.Root,
		WorkspaceGroup: p.WorkspaceGroup,
	}
	if cwd != "" {
		if rel, err := filepath.Rel(p.Root, cwd); err == nil && rel != "." {
			ref.RelativeCWD = rel
		}
	}
	return ref
}

func AttachServices(projects []model.ProjectRecord, services []model.ServiceRecord) []model.ProjectRecord {
	index := map[string]int{}
	for i := range projects {
		index[projects[i].ID] = i
	}
	for _, svc := range services {
		if svc.Project == nil {
			continue
		}
		if i, ok := index[svc.Project.ID]; ok {
			projects[i].RuntimeServices = append(projects[i].RuntimeServices, svc.ID)
		}
	}
	return projects
}

func shouldSkipDir(name string) bool {
	switch name {
	case ".git", "node_modules", "vendor", ".next", "dist", "build", "target", ".venv", "__pycache__", ".cache":
		return true
	default:
		return false
	}
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func stableID(path string) string {
	sum := sha1.Sum([]byte(path))
	return hex.EncodeToString(sum[:])[:12]
}

func workspaceGroup(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return filepath.Base(root)
	}
	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) == 0 || parts[0] == "." {
		return filepath.Base(root)
	}
	return parts[0]
}

func summarizeOpenSpec(projectRoot string, available bool) model.OpenSpecSummary {
	s := model.OpenSpecSummary{Available: available}
	if !available {
		return s
	}
	changesDir := filepath.Join(projectRoot, "openspec", "changes")
	entries, _ := os.ReadDir(changesDir)
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "archive" || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		s.ActiveChanges = append(s.ActiveChanges, entry.Name())
	}
	archiveEntries, _ := os.ReadDir(filepath.Join(changesDir, "archive"))
	for _, entry := range archiveEntries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			s.ArchivedCount++
		}
	}
	specEntries, _ := os.ReadDir(filepath.Join(projectRoot, "openspec", "specs"))
	for _, entry := range specEntries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			s.Specs = append(s.Specs, entry.Name())
		}
	}
	sort.Strings(s.ActiveChanges)
	sort.Strings(s.Specs)
	return s
}
