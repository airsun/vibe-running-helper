package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverFindsGitOpenSpecAndMetadataProjects(t *testing.T) {
	root := t.TempDir()
	projectRoot := filepath.Join(root, "vibe-tech", "demo")
	for _, dir := range []string{
		filepath.Join(projectRoot, ".git"),
		filepath.Join(projectRoot, "openspec", "changes", "add-demo"),
		filepath.Join(projectRoot, ".claude"),
		filepath.Join(projectRoot, ".codex"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	projects, err := Discover([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 {
		t.Fatalf("projects = %d, want 1", len(projects))
	}
	got := projects[0]
	if got.Name != "demo" || !got.HasGit || !got.HasOpenSpec || !got.HasClaude || !got.HasCodex {
		t.Fatalf("project = %#v", got)
	}
	if got.WorkspaceGroup != "vibe-tech" {
		t.Fatalf("workspace group = %q", got.WorkspaceGroup)
	}
	if len(got.OpenSpec.ActiveChanges) != 1 || got.OpenSpec.ActiveChanges[0] != "add-demo" {
		t.Fatalf("openspec summary = %#v", got.OpenSpec)
	}
}
