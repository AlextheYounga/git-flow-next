package cmd

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gittower/git-flow-next/internal/agents"
	"github.com/spf13/cobra"
)

var agentsCmd = &cobra.Command{
	Use:   "agents",
	Short: "Manage agent documentation",
}

var agentsDocsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Materialize embedded agent documentation",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		repo := mustOpenRepo()
		if err := agents.MaterializeDocs(repo.WorkTree()); err != nil {
			return err
		}
		if err := ensureWorktreeExcluded(repo); err != nil {
			return err
		}
		return chooseAgentProfile(repo.WorkTree())
	},
}

var agentsClarifyCmd = &cobra.Command{
	Use:   "clarify <name>",
	Short: "Create a clarification document for the current plan",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		repo := mustOpenRepo()
		return createClarification(repo.WorkTree(), args[0])
	},
}

func chooseAgentProfile(root string) error {
	path := filepath.Join(root, "AGENTS.md")
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("AGENTS.md already exists; refusing to overwrite it")
	} else if !os.IsNotExist(err) {
		return err
	}
	choices := []string{"genericdev", "ponytail", "wisedev"}
	fmt.Println("Choose an AGENTS.md template:")
	for i, choice := range choices {
		fmt.Printf("%d. %s\n", i+1, choice)
	}
	fmt.Print("Selection [1]: ")
	selection := 1
	input, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err == nil && strings.TrimSpace(input) != "" {
		selection, err = strconv.Atoi(strings.TrimSpace(input))
		if err != nil || selection < 1 || selection > len(choices) {
			return fmt.Errorf("invalid template selection")
		}
	}
	contents, err := fs.ReadFile(agents.Templates(), filepath.ToSlash(filepath.Join("templates/agentsmd", choices[selection-1]+".md")))
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		return fmt.Errorf("write AGENTS.md: %w", err)
	}
	fmt.Printf("Created %s from %s\n", path, choices[selection-1])
	return nil
}

func createClarification(root, name string) error {
	if name == "" || strings.ContainsAny(name, "/\\ \t\n") || strings.HasPrefix(name, ".") {
		return fmt.Errorf("invalid clarification name '%s'", name)
	}
	branch, err := currentBranch(root)
	if err != nil {
		return err
	}
	planDir := filepath.Join(root, "docs/plans", filepath.FromSlash(branch))
	if info, err := os.Stat(planDir); err != nil || !info.IsDir() {
		return fmt.Errorf("no plan directory at '%s'", planDir)
	}
	next := 4
	entries, err := os.ReadDir(planDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if len(entry.Name()) >= 2 {
			if number, err := strconv.Atoi(entry.Name()[:2]); err == nil && number >= next {
				next = number + 1
			}
		}
	}
	contents, err := fs.ReadFile(agents.Templates(), "templates/planning/clarity.md")
	if err != nil {
		return err
	}
	path := filepath.Join(planDir, fmt.Sprintf("%02d-%s-clarity.md", next, name))
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("write clarification: %w", err)
	}
	defer file.Close()
	if _, err := file.Write(contents); err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

func currentBranch(root string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = root
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("determine current branch: %w", err)
	}
	branch := strings.TrimSpace(string(output))
	if branch == "" || branch == "HEAD" {
		return "", fmt.Errorf("cannot clarify a detached HEAD")
	}
	return branch, nil
}

func init() {
	rootCmd.AddCommand(agentsCmd)
	agentsCmd.AddCommand(agentsDocsCmd, agentsClarifyCmd)
}
