package ui

import (
	"fmt"

	"github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
	"github.com/felixtorres/git-prune/internal/prune"
)

var (
	red    = color.New(color.FgRed)
	green  = color.New(color.FgGreen)
	yellow = color.New(color.FgYellow)
	blue   = color.New(color.FgBlue)
	bold   = color.New(color.Bold)
)

// PrintHeader prints the application header
func PrintHeader() {
	fmt.Println()
	blue.Print("ℹ ")
	fmt.Println("Git Branch Pruning Tool")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()
}

// PrintInfo prints an info message
func PrintInfo(msg string) {
	blue.Print("ℹ ")
	fmt.Println(msg)
}

// PrintSuccess prints a success message
func PrintSuccess(msg string) {
	green.Print("✓ ")
	fmt.Println(msg)
}

// PrintWarning prints a warning message
func PrintWarning(msg string) {
	yellow.Print("⚠ ")
	fmt.Println(msg)
}

// PrintError prints an error message
func PrintError(msg string) {
	red.Print("✗ ")
	fmt.Println(msg)
}

// PrintCurrentBranch prints the current branch info
func PrintCurrentBranch(branch string) {
	blue.Print("ℹ ")
	fmt.Print("Current branch: ")
	yellow.Println(branch)
}

// PrintProtectedBranches prints the list of protected branches
func PrintProtectedBranches(branches []string) {
	fmt.Println()
	blue.Print("ℹ ")
	fmt.Println("Protected branches (will not be deleted):")
	for _, branch := range branches {
		fmt.Printf("  - %s\n", branch)
	}
	fmt.Println()
}

// PrintStaleBranches prints the list of stale branches
func PrintStaleBranches(branches []string) {
	yellow.Print("⚠ ")
	fmt.Printf("Found %d stale branch(es) to delete:\n", len(branches))
	fmt.Println()
	for _, branch := range branches {
		red.Print("  ✗ ")
		fmt.Println(branch)
	}
	fmt.Println()
}

// PrintSummary prints a summary of the branch analysis
func PrintSummary(analysis *prune.BranchAnalysis) {
	blue.Print("ℹ ")
	fmt.Println("Summary:")
	fmt.Printf("  - Protected branches: %d\n", len(analysis.Protected))
	fmt.Printf("  - Active branches: %d\n", len(analysis.Active))
	fmt.Printf("  - Stale branches: %d\n", len(analysis.Stale))
	fmt.Println()
}

// PrintNoStaleBranches prints a message when no stale branches are found
func PrintNoStaleBranches(analysis *prune.BranchAnalysis) {
	green.Print("✓ ")
	fmt.Println("No stale branches found. Your repository is clean!")
	fmt.Println()
	blue.Print("ℹ ")
	fmt.Println("Summary:")
	fmt.Printf("  - Protected branches: %d\n", len(analysis.Protected))
	fmt.Printf("  - Active branches: %d\n", len(analysis.Active))
}

// ConfirmDeletion prompts the user to confirm deletion
func ConfirmDeletion(count int) (bool, error) {
	yellow.Print("⚠ ")
	fmt.Printf("This will permanently delete %d branch(es).\n", count)

	confirm := false
	prompt := &survey.Confirm{
		Message: "Do you want to continue?",
		Default: false,
	}
	err := survey.AskOne(prompt, &confirm)
	if err != nil {
		return false, err
	}
	fmt.Println()
	return confirm, nil
}

// PrintDeletionStart prints a message at the start of deletion
func PrintDeletionStart() {
	blue.Print("ℹ ")
	fmt.Println("Deleting stale branches...")
	fmt.Println()
}

// PrintDeletionProgress prints progress for each branch deletion
func PrintDeletionProgress(branch string, success bool) {
	if success {
		green.Print("✓ ")
		fmt.Printf("Deleted: %s\n", branch)
	} else {
		red.Print("✗ ")
		fmt.Printf("Failed to delete: %s\n", branch)
	}
}

// PrintFinalSummary prints the final summary after deletion
func PrintFinalSummary(deleted, failed int) {
	fmt.Println()
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	if failed == 0 {
		green.Print("✓ ")
		fmt.Printf("Successfully deleted %d branch(es)\n", deleted)
	} else {
		yellow.Print("⚠ ")
		fmt.Printf("Deleted %d branch(es), failed to delete %d\n", deleted, failed)
	}
	fmt.Println()
}

// PrintDryRunMessage prints a message for dry run mode
func PrintDryRunMessage() {
	blue.Print("ℹ ")
	fmt.Println("Dry run mode - no branches were deleted")
	fmt.Println()
	blue.Print("ℹ ")
	fmt.Println("To delete these branches, run without --dry-run flag")
}
