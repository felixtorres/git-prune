package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/felixtorres/git-prune/internal/prune"
)

var (
	red    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	green  = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	yellow = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	blue   = lipgloss.NewStyle().Foreground(lipgloss.Color("12"))
	bold   = lipgloss.NewStyle().Bold(true)
)

// PrintHeader prints the application header
func PrintHeader() {
	fmt.Println()
	fmt.Print(blue.Render("ℹ "))
	fmt.Println("Git Branch Pruning Tool")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()
}

// PrintInfo prints an info message
func PrintInfo(msg string) {
	fmt.Print(blue.Render("ℹ "))
	fmt.Printf(" %s\n", msg)
}

// PrintSuccess prints a success message
func PrintSuccess(msg string) {
	fmt.Print(green.Render("✓ "))
	fmt.Printf(" %s\n", msg)
}

// PrintWarning prints a warning message
func PrintWarning(msg string) {
	fmt.Print(yellow.Render("⚠ "))
	fmt.Printf(" %s\n", msg)
}

// PrintError prints an error message
func PrintError(msg string) {
	fmt.Print(red.Render("✗ "))
	fmt.Printf(" %s\n", msg)
}

// PrintCurrentBranch prints the current branch info
func PrintCurrentBranch(branch string) {
	fmt.Print(blue.Render("ℹ "))
	fmt.Print(" Current branch: ")
	fmt.Println(yellow.Render(branch))
}

// PrintProtectedBranches prints the list of protected branches
func PrintProtectedBranches(branches []string) {
	fmt.Println()
	fmt.Print(blue.Render("ℹ "))
	fmt.Println(" Protected branches (will not be deleted):")
	for _, branch := range branches {
		fmt.Printf("  - %s\n", branch)
	}
	fmt.Println()
}

// PrintStaleBranches prints the list of stale branches
func PrintStaleBranches(branches []string) {
	fmt.Print(yellow.Render("⚠ "))
	fmt.Printf(" Found %d stale branch(es) to delete:\n", len(branches))
	fmt.Println()
	for _, branch := range branches {
		fmt.Print(red.Render("  ✗ "))
		fmt.Printf(" %s\n", branch)
	}
	fmt.Println()
}

// PrintSummary prints a summary of the branch analysis
func PrintSummary(analysis *prune.BranchAnalysis) {
	fmt.Print(blue.Render("ℹ "))
	fmt.Println(" Summary:")
	fmt.Printf("  - Protected branches: %d\n", len(analysis.Protected))
	fmt.Printf("  - Active branches: %d\n", len(analysis.Active))
	fmt.Printf("  - Stale branches: %d\n", len(analysis.Stale))
	fmt.Println()
}

// PrintNoStaleBranches prints a message when no stale branches are found
func PrintNoStaleBranches(analysis *prune.BranchAnalysis) {
	fmt.Print(green.Render("✓ "))
	fmt.Println(" No stale branches found. Your repository is clean!")
	fmt.Println()
	fmt.Print(blue.Render("ℹ "))
	fmt.Println(" Summary:")
	fmt.Printf("  - Protected branches: %d\n", len(analysis.Protected))
	fmt.Printf("  - Active branches: %d\n", len(analysis.Active))
}

// confirmModel is the Bubble Tea model for confirmation
type confirmModel struct {
	count    int
	choice   bool
	quitting bool
}

func (m confirmModel) Init() tea.Cmd {
	return nil
}

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch strings.ToLower(msg.String()) {
		case "y", "yes":
			m.choice = true
			m.quitting = true
			return m, tea.Quit
		case "n", "no", "q", "ctrl+c", "esc":
			m.choice = false
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m confirmModel) View() string {
	if m.quitting {
		return ""
	}

	warning := yellow.Render("⚠ ") + fmt.Sprintf(" This will permanently delete %d branch(es).\n", m.count)
	prompt := bold.Render("Do you want to continue? [y/N] ")

	return warning + prompt
}

// ConfirmDeletion prompts the user to confirm deletion using Bubble Tea
func ConfirmDeletion(count int) (bool, error) {
	m := confirmModel{count: count, choice: false}
	p := tea.NewProgram(m)

	finalModel, err := p.Run()
	if err != nil {
		return false, err
	}

	result := finalModel.(confirmModel)
	fmt.Println()
	return result.choice, nil
}

// PrintDeletionStart prints a message at the start of deletion
func PrintDeletionStart() {
	fmt.Print(blue.Render("ℹ "))
	fmt.Println(" Deleting stale branches...")
	fmt.Println()
}

// PrintDeletionProgress prints progress for each branch deletion
func PrintDeletionProgress(branch string, success bool) {
	if success {
		fmt.Print(green.Render("✓ "))
		fmt.Printf(" Deleted: %s\n", branch)
	} else {
		fmt.Print(red.Render("✗ "))
		fmt.Printf(" Failed to delete: %s\n", branch)
	}
}

// PrintFinalSummary prints the final summary after deletion
func PrintFinalSummary(deleted, failed int) {
	fmt.Println()
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	if failed == 0 {
		fmt.Print(green.Render("✓ "))
		fmt.Printf(" Successfully deleted %d branch(es)\n", deleted)
	} else {
		fmt.Print(yellow.Render("⚠ "))
		fmt.Printf(" Deleted %d branch(es), failed to delete %d\n", deleted, failed)
	}
	fmt.Println()
}

// PrintDryRunMessage prints a message for dry run mode
func PrintDryRunMessage() {
	fmt.Print(blue.Render("ℹ "))
	fmt.Println(" Dry run mode - no branches were deleted")
	fmt.Println()
	fmt.Print(blue.Render("ℹ "))
	fmt.Println(" To delete these branches, run without --dry-run flag")
}
