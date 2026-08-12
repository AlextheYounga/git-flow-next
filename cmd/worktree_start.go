package cmd

import (
	"path/filepath"
	"strings"

	"github.com/gittower/git-flow-next/internal/git"
)

func isGitFlowStartWorktree(repo *git.Repo, branch string) bool {
	path, err := repo.WorktreeForBranch(branch)
	if err != nil || path == "" {
		return false
	}
	root := filepath.Join(filepath.Clean(repo.WorkTree()), ".worktrees") + string(filepath.Separator)
	return strings.HasPrefix(filepath.Clean(path), root)
}
