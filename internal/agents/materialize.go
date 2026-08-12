package agents

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// MaterializeDocs creates the shared agent documentation directories and files.
// Existing files are preserved; generated files are only written when absent.
func MaterializeDocs(root string) error {
	paths := []string{
		"docs/plans",
		"docs/conventions",
		".agents/skills/acta",
		".worktrees",
	}
	for _, path := range paths {
		if err := os.MkdirAll(filepath.Join(root, path), 0o755); err != nil {
			return fmt.Errorf("create %s: %w", path, err)
		}
	}

	return fs.WalkDir(templateFiles, "templates", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel("templates", path)
		if err != nil {
			return err
		}
		contents, err := fs.ReadFile(templateFiles, path)
		if err != nil {
			return err
		}
		var destination string
		switch {
		case filepath.Dir(rel) == "conventions":
			destination = filepath.Join(root, "docs/conventions", filepath.Base(rel))
		case filepath.Dir(rel) == "skills/acta":
			destination = filepath.Join(root, ".agents/skills/acta", filepath.Base(rel))
		default:
			return nil
		}
		if _, err := os.Stat(destination); err == nil {
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := os.WriteFile(destination, contents, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", destination, err)
		}
		return nil
	})
}

// WritePlanDocs writes the initial plan files into a worktree.
func WritePlanDocs(worktree, branch string) (string, error) {
	planDir := filepath.Join(worktree, "docs/plans", filepath.FromSlash(branch))
	if err := os.MkdirAll(planDir, 0o755); err != nil {
		return "", fmt.Errorf("create plan directory: %w", err)
	}
	for _, name := range []string{"01-idea.md", "02-plan.md", "03-tasks.md"} {
		contents, err := fs.ReadFile(templateFiles, filepath.ToSlash(filepath.Join("templates/planning", name)))
		if err != nil {
			return "", err
		}
		path := filepath.Join(planDir, name)
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return "", fmt.Errorf("write %s: %w", path, err)
		}
		if _, err := file.Write(contents); err != nil {
			file.Close()
			return "", fmt.Errorf("write %s: %w", path, err)
		}
		if err := file.Close(); err != nil {
			return "", err
		}
	}
	return planDir, nil
}
