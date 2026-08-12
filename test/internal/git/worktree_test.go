package git_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gittower/git-flow-next/internal/mergestate"
	"github.com/gittower/git-flow-next/test/testutil"
)

func TestGetGitDirInRegularRepo(t *testing.T) {
	t.Parallel()
	dir := testutil.SetupTestRepo(t)
	defer testutil.CleanupTestRepo(t, dir)
	repo := openRepo(t, dir)
	gitDir := repo.GitDir()
	if !filepath.IsAbs(gitDir) {
		t.Errorf("Expected GitDir() to be absolute, got %q", gitDir)
	}
	if _, err := os.Stat(gitDir); err != nil {
		t.Errorf("GitDir() does not exist: %v", err)
	}
}

func TestGetGitDirInWorktree(t *testing.T) {
	t.Parallel()
	mainRepo := testutil.SetupTestRepo(t)
	defer testutil.CleanupTestRepo(t, mainRepo)
	worktreePath, err := os.MkdirTemp("", "git-flow-worktree-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp directory for worktree: %v", err)
	}
	defer os.RemoveAll(worktreePath)
	os.RemoveAll(worktreePath)
	if _, err = testutil.RunGit(t, mainRepo, "worktree", "add", worktreePath, "-b", "worktree-branch"); err != nil {
		t.Fatalf("Failed to create worktree: %v", err)
	}
	repo := openRepo(t, worktreePath)
	gitDir := repo.GitDir()
	if !filepath.IsAbs(gitDir) {
		t.Errorf("Expected worktree GitDir() to be absolute, got %q", gitDir)
	}
	if !strings.Contains(gitDir, "worktrees") {
		t.Errorf("Expected GitDir() path to contain 'worktrees', got %q", gitDir)
	}
}

func TestMergeStateSaveLoadInWorktree(t *testing.T) {
	t.Parallel()
	mainRepo := testutil.SetupTestRepo(t)
	defer testutil.CleanupTestRepo(t, mainRepo)
	worktreePath, err := os.MkdirTemp("", "git-flow-worktree-state-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(worktreePath)
	os.RemoveAll(worktreePath)
	if _, err = testutil.RunGit(t, mainRepo, "worktree", "add", worktreePath, "-b", "worktree-branch"); err != nil {
		t.Fatal(err)
	}
	repo := openRepo(t, worktreePath)
	state := &mergestate.MergeState{Action: "finish", BranchType: "feature", BranchName: "test-feature", CurrentStep: "delete_branch", ParentBranch: "main", MergeStrategy: "merge", FullBranchName: "worktree-branch"}
	if err := mergestate.SaveMergeState(repo, state); err != nil {
		t.Fatal(err)
	}
	stateFilePath := filepath.Join(repo.GitDir(), "gitflow", "state", "merge.json")
	if _, err := os.Stat(stateFilePath); os.IsNotExist(err) {
		t.Errorf("State file was not created at expected path: %s", stateFilePath)
	}
	loaded, err := mergestate.LoadMergeState(repo)
	if err != nil {
		t.Fatal(err)
	}
	if loaded == nil {
		t.Fatal("LoadMergeState returned nil in worktree")
	}
	if loaded.BranchName != state.BranchName || loaded.BranchType != state.BranchType {
		t.Errorf("Loaded state differs: %+v", loaded)
	}
	if !mergestate.IsMergeInProgress(repo) {
		t.Error("IsMergeInProgress returned false after saving state in worktree")
	}
	if err := mergestate.ClearMergeState(repo); err != nil {
		t.Fatal(err)
	}
	if mergestate.IsMergeInProgress(repo) {
		t.Error("merge state remained")
	}
}

func TestMergeStateNotSharedBetweenWorktrees(t *testing.T) {
	t.Parallel()
	mainRepo := testutil.SetupTestRepo(t)
	defer testutil.CleanupTestRepo(t, mainRepo)
	worktree1, err := os.MkdirTemp("", "git-flow-worktree1-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(worktree1)
	os.RemoveAll(worktree1)
	if _, err = testutil.RunGit(t, mainRepo, "worktree", "add", worktree1, "-b", "worktree1-branch"); err != nil {
		t.Fatal(err)
	}
	worktree2, err := os.MkdirTemp("", "git-flow-worktree2-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(worktree2)
	os.RemoveAll(worktree2)
	if _, err = testutil.RunGit(t, mainRepo, "worktree", "add", worktree2, "-b", "worktree2-branch"); err != nil {
		t.Fatal(err)
	}
	repo1, repo2 := openRepo(t, worktree1), openRepo(t, worktree2)
	state := &mergestate.MergeState{Action: "finish", BranchType: "feature", BranchName: "worktree1-feature", CurrentStep: "delete_branch", FullBranchName: "worktree1-branch", ParentBranch: "main"}
	if err := mergestate.SaveMergeState(repo1, state); err != nil {
		t.Fatal(err)
	}
	if mergestate.IsMergeInProgress(repo2) {
		t.Error("Worktree2 should not see merge state from worktree1")
	}
	loaded, err := mergestate.LoadMergeState(repo2)
	if err != nil {
		t.Fatal(err)
	}
	if loaded != nil {
		t.Errorf("Worktree2 loaded state: %+v", loaded)
	}
	if !mergestate.IsMergeInProgress(repo1) {
		t.Error("Worktree1 should still have merge state")
	}
}

func TestWorktreeForBranchNoWorktree(t *testing.T) {
	t.Parallel()
	dir := testutil.SetupTestRepo(t)
	defer testutil.CleanupTestRepo(t, dir)
	if _, err := testutil.RunGit(t, dir, "checkout", "-b", "feature/alone"); err != nil {
		t.Fatal(err)
	}
	if _, err := testutil.RunGit(t, dir, "checkout", "main"); err != nil {
		t.Fatal(err)
	}
	path, err := openRepo(t, dir).WorktreeForBranch("feature/alone")
	if err != nil {
		t.Fatal(err)
	}
	if path != "" {
		t.Errorf("Expected no worktree, got %q", path)
	}
}

func TestWorktreeForBranchExistingWorktree(t *testing.T) {
	t.Parallel()
	mainRepo := testutil.SetupTestRepo(t)
	defer testutil.CleanupTestRepo(t, mainRepo)
	if _, err := testutil.RunGit(t, mainRepo, "checkout", "-b", "feature/wt"); err != nil {
		t.Fatal(err)
	}
	if _, err := testutil.RunGit(t, mainRepo, "checkout", "main"); err != nil {
		t.Fatal(err)
	}
	worktreePath, err := os.MkdirTemp("", "git-flow-wt-find-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(worktreePath)
	os.RemoveAll(worktreePath)
	if _, err = testutil.RunGit(t, mainRepo, "worktree", "add", worktreePath, "feature/wt"); err != nil {
		t.Fatal(err)
	}
	path, err := openRepo(t, mainRepo).WorktreeForBranch("feature/wt")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(path) != filepath.Clean(worktreePath) {
		t.Errorf("Expected %q, got %q", worktreePath, path)
	}
}

func TestWorktreeForBranchIgnoresCurrentWorktree(t *testing.T) {
	t.Parallel()
	mainRepo := testutil.SetupTestRepo(t)
	defer testutil.CleanupTestRepo(t, mainRepo)
	if _, err := testutil.RunGit(t, mainRepo, "checkout", "-b", "feature/current"); err != nil {
		t.Fatal(err)
	}
	path, err := openRepo(t, mainRepo).WorktreeForBranch("feature/current")
	if err != nil {
		t.Fatal(err)
	}
	if path != "" {
		t.Errorf("Expected no current worktree, got %q", path)
	}
}

func TestRemoveWorktree(t *testing.T) {
	t.Parallel()
	mainRepo := testutil.SetupTestRepo(t)
	defer testutil.CleanupTestRepo(t, mainRepo)
	worktreePath, err := os.MkdirTemp("", "git-flow-wt-remove-*")
	if err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(worktreePath)
	if _, err = testutil.RunGit(t, mainRepo, "worktree", "add", worktreePath, "-b", "feature/wt-remove"); err != nil {
		t.Fatal(err)
	}
	if err := openRepo(t, mainRepo).RemoveWorktree(worktreePath, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(worktreePath); !os.IsNotExist(err) {
		t.Errorf("Expected removal, stat error: %v", err)
	}
	if _, err := testutil.RunGit(t, mainRepo, "branch", "-D", "feature/wt-remove"); err != nil {
		t.Fatal(err)
	}
}

func TestRemoveWorktreeRefusesDirtyWithoutForce(t *testing.T) {
	t.Parallel()
	mainRepo := testutil.SetupTestRepo(t)
	defer testutil.CleanupTestRepo(t, mainRepo)
	worktreePath, err := os.MkdirTemp("", "git-flow-wt-dirty-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(worktreePath)
	os.RemoveAll(worktreePath)
	if _, err = testutil.RunGit(t, mainRepo, "worktree", "add", worktreePath, "-b", "feature/wt-dirty"); err != nil {
		t.Fatal(err)
	}
	if err := testutil.WriteFile(t, worktreePath, "untracked.txt", "dirty"); err != nil {
		t.Fatal(err)
	}
	if err := openRepo(t, mainRepo).RemoveWorktree(worktreePath, false); err == nil {
		t.Fatal("Expected dirty removal to fail")
	}
	if _, err := os.Stat(worktreePath); err != nil {
		t.Errorf("Expected worktree to remain: %v", err)
	}
	if err := openRepo(t, mainRepo).RemoveWorktree(worktreePath, true); err != nil {
		t.Fatal(err)
	}
}

func TestWorktreeHasChanges(t *testing.T) {
	t.Parallel()
	mainRepo := testutil.SetupTestRepo(t)
	defer testutil.CleanupTestRepo(t, mainRepo)
	worktreePath, err := os.MkdirTemp("", "git-flow-wt-status-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(worktreePath)
	os.RemoveAll(worktreePath)
	if _, err = testutil.RunGit(t, mainRepo, "worktree", "add", worktreePath, "-b", "feature/wt-status"); err != nil {
		t.Fatal(err)
	}
	dirty, err := openRepo(t, mainRepo).WorktreeHasChanges(worktreePath)
	if err != nil {
		t.Fatal(err)
	}
	if dirty {
		t.Error("Expected clean worktree")
	}
	if err := testutil.WriteFile(t, worktreePath, "untracked.txt", "dirty"); err != nil {
		t.Fatal(err)
	}
	dirty, err = openRepo(t, mainRepo).WorktreeHasChanges(worktreePath)
	if err != nil {
		t.Fatal(err)
	}
	if !dirty {
		t.Error("Expected dirty worktree")
	}
}
