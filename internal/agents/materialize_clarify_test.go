package agents

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWritePlanDocsRefusesExistingFiles(t *testing.T) {
	root := t.TempDir()
	if _, err := WritePlanDocs(root, "fix/example"); err != nil {
		t.Fatal(err)
	}
	if _, err := WritePlanDocs(root, "fix/example"); err == nil {
		t.Fatal("expected existing plan files to be rejected")
	}
	if _, err := os.Stat(filepath.Join(root, "docs/plans/fix/example/01-idea.md")); err != nil {
		t.Fatal(err)
	}
}
