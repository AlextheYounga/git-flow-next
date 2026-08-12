package git_test

import (
	"testing"

	"github.com/gittower/git-flow-next/internal/git"
	"github.com/stretchr/testify/require"
)

func TestParseWorktrees(t *testing.T) {
	worktrees := git.ParseWorktrees("worktree /repo\nHEAD abc\nbranch refs/heads/main\n\nworktree /repo/.worktrees/feat/demo\nHEAD def\nbranch refs/heads/feat/demo\n\nworktree /repo/detached\nHEAD ghi\n\n")
	require.Equal(t, []git.Worktree{{Path: "/repo", Branch: "main"}, {Path: "/repo/.worktrees/feat/demo", Branch: "feat/demo"}, {Path: "/repo/detached", Branch: "detached HEAD"}}, worktrees)
}
