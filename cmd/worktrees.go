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

func selectWorktree(worktrees []git.Worktree, input *os.File, output io.Writer) (git.Worktree, error) {
	if term.IsTerminal(int(input.Fd())) {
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

func selectWorktreeInteractively(worktrees []git.Worktree, input *os.File, output io.Writer) (git.Worktree, error) {
	state, err := term.MakeRaw(int(input.Fd()))
	if err != nil {
		return git.Worktree{}, fmt.Errorf("enable interactive worktree selection: %w", err)
	}
	defer term.Restore(int(input.Fd()), state)

	selection := 0
	rendered := false
	render := func() {
		if rendered {
			fmt.Fprintf(output, "\x1b[%dA", len(worktrees))
		}
		for i, worktree := range worktrees {
			marker := " "
			if i == selection {
				marker = ">"
			}
			fmt.Fprintf(output, "\x1b[2K%s %s  [%s]\n", marker, worktree.Path, worktree.Branch)
		}
		fmt.Fprint(output, "\x1b[2KEnter to select, arrows to move, Ctrl-C to cancel")
		rendered = true
	}
	render()

	var key [1]byte
	for {
		if _, err := input.Read(key[:]); err != nil {
			return git.Worktree{}, fmt.Errorf("read worktree selection: %w", err)
		}
		switch key[0] {
		case '\r', '\n':
			fmt.Fprint(output, "\n")
			return worktrees[selection], nil
		case 3:
			return git.Worktree{}, fmt.Errorf("worktree selection cancelled")
		case 27:
			var sequence [2]byte
			if _, err := io.ReadFull(input, sequence[:]); err != nil {
				return git.Worktree{}, fmt.Errorf("read worktree selection: %w", err)
			}
			if sequence[0] != '[' {
				continue
			}
			switch sequence[1] {
			case 'A':
				selection = (selection + len(worktrees) - 1) % len(worktrees)
			case 'B':
				selection = (selection + 1) % len(worktrees)
			default:
				continue
			}
			render()
		}
	}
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
