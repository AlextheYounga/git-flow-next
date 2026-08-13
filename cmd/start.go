package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gittower/git-flow-next/internal/config"
	"github.com/gittower/git-flow-next/internal/errors"
	"github.com/gittower/git-flow-next/internal/git"
	"github.com/gittower/git-flow-next/internal/hooks"
)

// StartCommand is the implementation of the start command for topic branches
// If shouldFetch is nil, the function will check config for fetch preference
// If base is empty, the function will use the configured starting point
func StartCommand(branchType string, name string, base string, shouldFetch *bool) {
	repo := mustOpenRepo()
	if err := start(repo, branchType, name, base, shouldFetch); err != nil {
		var exitCode errors.ExitCode
		if flowErr, ok := err.(errors.Error); ok {
			exitCode = flowErr.ExitCode()
		} else {
			exitCode = errors.ExitCodeGitError
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(int(exitCode))
	}
}

// start performs the actual branch creation logic with optional fetch and returns any errors
func start(repo *git.Repo, branchType string, name string, base string, shouldFetch *bool) error {
	// Validate that git-flow is initialized
	initialized, err := config.IsInitialized(repo)
	if err != nil {
		return &errors.GitError{Operation: "check if git-flow is initialized", Err: err}
	}
	if !initialized {
		return &errors.NotInitializedError{}
	}

	// Apply version filter for any branch type. The filter script
	// (filter-flow-{branchType}-start-version) decides what to do; when no name
	// was provided, it runs with an empty version argument and may supply one.
	filteredName, err := hooks.RunVersionFilter(repo, branchType, name)
	if err != nil {
		return &errors.GitError{Operation: "run version filter", Err: err}
	}
	if filteredName != name {
		if name == "" {
			fmt.Printf("Version filter derived name '%s'\n", filteredName)
		} else {
			fmt.Printf("Version filter changed '%s' to '%s'\n", name, filteredName)
		}
		name = filteredName
	}

	// Fall back to the empty-name error only when neither an explicit name nor a
	// version filter supplied one.
	if name == "" {
		return &errors.EmptyBranchNameError{}
	}

	// Get configuration
	cfg, err := config.Load(repo)
	if err != nil {
		return &errors.GitError{Operation: "load configuration", Err: err}
	}

	// Get branch configuration
	branchConfig, ok := cfg.Branches[branchType]
	if !ok {
		return &errors.InvalidBranchTypeError{BranchType: branchType}
	}

	// Get full branch name
	fullBranchName := branchConfig.Prefix + name

	// Get start point
	startPoint := branchConfig.Parent
	if branchConfig.StartPoint != "" {
		// If start point is specified in config, use it instead of parent
		startPoint = branchConfig.StartPoint
	}
	if base != "" {
		// If base argument is provided, it overrides the configured starting point
		startPoint = base
	}

	// Build hook context
	hookCtx := hooks.HookContext{
		BranchType: branchType,
		BranchName: name,
		FullBranch: fullBranchName,
		BaseBranch: startPoint,
		Origin:     cfg.Remote,
	}
	// Set version for branches configured with tagging
	if branchConfig.Tag {
		hookCtx.Version = name
	}

	// Run start operation wrapped with hooks
	return hooks.WithHooks(repo, branchType, hooks.HookActionStart, hookCtx, func() error {
		return executeStart(repo, branchType, name, base, shouldFetch, cfg, branchConfig, fullBranchName, startPoint)
	})
}

// executeStart performs the actual start operation (called within hooks wrapper)
func executeStart(repo *git.Repo, branchType string, name string, base string, shouldFetch *bool, cfg *config.Config, branchConfig config.BranchConfig, fullBranchName string, startPoint string) error {
	// Determine if we should fetch using the shared resolver (default true for start):
	// Layer 1 default -> gitflow.<type>.start.fetch config -> CLI flag.
	remoteName := cfg.Remote
	if config.ResolveStartShouldFetch(cfg, branchType, shouldFetch) {
		// Skip silently when no remote is configured (no "Fetching" line, no error).
		if repo.RemoteExists(remoteName) {
			fmt.Printf("Fetching from %s...\n", remoteName)
			// Non-fatal: a failed fetch is a warning; start has no sync gate.
			if err := repo.Fetch(remoteName); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
			}
		}
	}

	// Check if branch already exists
	if err := repo.BranchExists(fullBranchName); err == nil {
		return &errors.BranchExistsError{BranchName: fullBranchName}
	}

	// Check if start point exists (can be branch, tag, or commit)
	if err := repo.BranchOrCommitExists(startPoint); err != nil {
		return &errors.BranchNotFoundError{BranchName: startPoint}
	}

	// Release branches stay in the main worktree so release preparation remains
	// tied to the current checkout. Other branch types use linked worktrees.
	if branchType == "release" {
		if err := repo.CreateBranch(fullBranchName, startPoint); err != nil {
			return &errors.GitError{Operation: "create branch", Err: err}
		}
		if err := repo.SetBaseBranch(fullBranchName, startPoint); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: Failed to store base branch: %v\n", err)
		}
		fmt.Printf("Created branch '%s' from '%s'\n", fullBranchName, startPoint)
		return nil
	}

	// Create branch without changing the current checkout.
	err := repo.CreateBranchWithoutCheckout(fullBranchName, startPoint)
	if err != nil {
		return &errors.GitError{Operation: "create branch", Err: err}
	}

	// Store the start point in Git config
	if err := repo.SetBaseBranch(fullBranchName, startPoint); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to store base branch: %v\n", err)
	}

	fmt.Printf("Created branch '%s' from '%s'\n", fullBranchName, startPoint)
	worktreePath := filepath.Join(repo.WorkTree(), ".worktrees", filepath.FromSlash(fullBranchName))
	if err := repo.AddWorktree(worktreePath, fullBranchName); err != nil {
		_ = repo.DeleteBranch(fullBranchName, true)
		return err
	}
	if err := ensureWorktreeExcluded(repo); err != nil {
		_ = repo.RemoveWorktree(worktreePath, true)
		_ = repo.DeleteBranch(fullBranchName, true)
		return err
	}
	fmt.Printf("Created worktree '%s'\n", worktreePath)
	return nil
}

func ensureWorktreeExcluded(repo *git.Repo) error {
	infoDir := filepath.Join(repo.CommonGitDir(), "info")
	if err := os.MkdirAll(infoDir, 0o755); err != nil {
		return fmt.Errorf("create Git info directory: %w", err)
	}
	path := filepath.Join(infoDir, "exclude")
	contents, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read Git exclude file: %w", err)
	}
	if strings.Contains(string(contents), "# begin git-flow-next") {
		return nil
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open Git exclude file: %w", err)
	}
	defer file.Close()
	if len(contents) > 0 && !strings.HasSuffix(string(contents), "\n") {
		if _, err := file.WriteString("\n"); err != nil {
			return err
		}
	}
	_, err = file.WriteString("# begin git-flow-next\n/.worktrees/\n# end git-flow-next\n")
	return err
}
