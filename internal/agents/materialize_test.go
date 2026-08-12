package agents

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMaterializeDocsPreservesExistingFiles(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "docs/conventions/clean-code.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("local\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := MaterializeDocs(root); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "local\n" {
		t.Fatalf("existing file was overwritten: %q", contents)
	}
	for _, required := range []string{
		"docs/plans",
		"docs/conventions/abstraction-guide.md",
		".agents/skills/acta/SKILL.md",
		".worktrees",
	} {
		if _, err := os.Stat(filepath.Join(root, required)); err != nil {
			t.Errorf("expected %s: %v", required, err)
		}
	}
}

func TestWritePlanDocsUsesBranchPath(t *testing.T) {
	root := t.TempDir()
	path, err := WritePlanDocs(root, "feat/example")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "docs/plans/feat/example"); path != want {
		t.Fatalf("path = %q, want %q", path, want)
	}
	for _, name := range []string{"01-idea.md", "02-plan.md", "03-tasks.md"} {
		if _, err := os.Stat(filepath.Join(path, name)); err != nil {
			t.Errorf("expected %s: %v", name, err)
		}
	}
}
