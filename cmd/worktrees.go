package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/gittower/git-flow-next/internal/git"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var worktreesCmd = &cobra.Command{
	Use:   "worktrees",
	Short: "Choose a worktree and copy its path",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		repo := mustOpenRepo()
		worktrees, err := repo.ListWorktrees()
		if err != nil {
			return err
		}
		if len(worktrees) == 0 {
			return fmt.Errorf("no worktrees found in the current repository")
		}
		selected, err := chooseWorktree(worktrees, os.Stdin)
		if err != nil {
			return err
		}
		if err := copyToClipboard(selected.Path); err != nil {
			return err
		}
		fmt.Printf("copied %s\n\nbranch: %s\nworktree: %s\nplans: %s\n", selected.Path, selected.Branch, selected.Path, filepath.Join(selected.Path, "docs/plans", filepath.FromSlash(selected.Branch)))
		return nil
	},
}

func chooseWorktree(worktrees []git.Worktree, input *os.File) (git.Worktree, error) {
	return selectWorktree(worktrees, input, os.Stdout)
}

func selectWorktree(worktrees []git.Worktree, input, output *os.File) (git.Worktree, error) {
	if term.IsTerminal(int(input.Fd())) && term.IsTerminal(int(output.Fd())) {
		return selectWorktreeInteractively(worktrees, input, output)
	}
	return selectWorktreeByNumber(worktrees, input, output)
}

func selectWorktreeByNumber(worktrees []git.Worktree, input *os.File, output io.Writer) (git.Worktree, error) {
	for i, worktree := range worktrees {
		fmt.Fprintf(output, "%d. %s  [%s]\n", i+1, worktree.Path, worktree.Branch)
	}
	fmt.Fprint(output, "Choose a worktree [1]: ")
	selection := 1
	line, err := bufio.NewReader(input).ReadString('\n')
	if err == nil && strings.TrimSpace(line) != "" {
		selection, err = strconv.Atoi(strings.TrimSpace(line))
		if err != nil || selection < 1 || selection > len(worktrees) {
			return git.Worktree{}, fmt.Errorf("invalid worktree selection")
		}
	}
	return worktrees[selection-1], nil
}

func selectWorktreeInteractively(worktrees []git.Worktree, input, output *os.File) (git.Worktree, error) {
	options := make([]string, len(worktrees))
	for i, worktree := range worktrees {
		options[i] = fmt.Sprintf("%s  [%s]", worktree.Path, worktree.Branch)
	}

	selected := options[0]
	prompt := &survey.Select{
		Message: "Choose a worktree:",
		Options: options,
		Default: options[0],
	}
	if err := survey.AskOne(prompt, &selected, survey.WithStdio(input, output, os.Stderr)); err != nil {
		return git.Worktree{}, fmt.Errorf("select worktree: %w", err)
	}
	for i, option := range options {
		if selected == option {
			return worktrees[i], nil
		}
	}
	return git.Worktree{}, fmt.Errorf("selected worktree is unavailable")
}

func copyToClipboard(path string) error {
	commands := [][]string{{"wl-copy"}, {"pbcopy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}}
	var failures []string
	for _, args := range commands {
		command := exec.Command(args[0], args[1:]...)
		command.Stdin = strings.NewReader(path)
		if err := command.Run(); err == nil {
			return nil
		} else {
			failures = append(failures, fmt.Sprintf("%s: %v", strings.Join(args, " "), err))
		}
	}
	return fmt.Errorf("unable to copy worktree path to clipboard; install wl-copy, pbcopy, xclip, or xsel (%s)", strings.Join(failures, "; "))
}

func init() {
	rootCmd.AddCommand(worktreesCmd)
}
