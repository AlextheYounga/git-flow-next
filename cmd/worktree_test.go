package cmd

import (
	"os"
	"strings"
	"testing"

	"github.com/gittower/git-flow-next/internal/git"
)

func TestSelectWorktreeByNumber(t *testing.T) {
	input, err := os.CreateTemp(t.TempDir(), "selection")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := input.WriteString("2\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := input.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	worktrees := []git.Worktree{{Path: "/repo", Branch: "main"}, {Path: "/repo/.worktrees/feature/demo", Branch: "feature/demo"}}
	selected, err := selectWorktreeByNumber(worktrees, input, &strings.Builder{})
	if err != nil {
		t.Fatal(err)
	}
	if selected != worktrees[1] {
		t.Fatalf("selected %v, want %v", selected, worktrees[1])
	}
}
