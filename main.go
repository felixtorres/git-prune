package main

import (
	"fmt"
	"os"

	"github.com/felixtorres/git-prune/internal/git"
	"github.com/felixtorres/git-prune/internal/prune"
	"github.com/felixtorres/git-prune/internal/ui"
	"github.com/spf13/cobra"
)

var (
	dryRun     bool
	force      bool
	keep       []string
	remote     string
	mergedOnly bool
	target     string
	verbose    bool
	version    = "1.0.0"
)

var rootCmd = &cobra.Command{
	Use:   "git-prune",
	Short: "Remove stale local branches that have been deleted on remote",
	Long: `git-prune removes local branches that no longer exist on the remote repository.

By default, it protects common branches (main, master, develop, staging, production)
and the currently checked out branch. You can add additional protected branches
using the --keep flag.`,
	Version: version,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runPrune()
	},
}

func init() {
	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be deleted without actually deleting")
	rootCmd.Flags().BoolVar(&force, "force", false, "Skip confirmation prompt")
	rootCmd.Flags().StringSliceVar(&keep, "keep", []string{}, "Protect additional branch from deletion (can be used multiple times)")
	rootCmd.Flags().StringVar(&remote, "remote", "origin", "Specify the remote to check against")
	rootCmd.Flags().BoolVar(&mergedOnly, "merged-only", false, "Only delete branches that have been merged")
	rootCmd.Flags().StringVar(&target, "target", "", "Target branch for merge check (defaults to main/master)")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Show verbose git command output")
}

func runPrune() error {
	// Print header
	ui.PrintHeader()

	// Check if we're in a git repository
	isRepo, err := git.IsGitRepository()
	if err != nil {
		return fmt.Errorf("failed to check git repository: %w", err)
	}
	if !isRepo {
		ui.PrintError("Not a git repository. Please run this command from within a git repository.")
		return fmt.Errorf("not a git repository")
	}

	// Get current branch
	currentBranch, err := git.GetCurrentBranch()
	if err != nil {
		return fmt.Errorf("failed to get current branch: %w", err)
	}
	ui.PrintCurrentBranch(currentBranch)

	// Build protected branches list
	protected := prune.GetDefaultProtected()
	protected = append(protected, keep...)
	protected = append(protected, currentBranch)

	// Show protected branches
	ui.PrintProtectedBranches(protected)

	// Fetch and prune remote-tracking branches
	ui.PrintInfo("Fetching remote information and pruning remote-tracking branches...")
	if err := git.FetchAndPrune(remote, verbose); err != nil {
		return fmt.Errorf("failed to fetch and prune: %w", err)
	}
	ui.PrintSuccess("Remote information updated")
	fmt.Println()

	// Analyze branches
	ui.PrintInfo("Analyzing local branches...")
	fmt.Println()

	localBranches, err := git.GetLocalBranches()
	if err != nil {
		return fmt.Errorf("failed to get local branches: %w", err)
	}

	opts := prune.Options{
		Remote:       remote,
		MergedOnly:   mergedOnly,
		TargetBranch: target,
		Verbose:      verbose,
	}

	analysis, err := prune.AnalyzeBranches(localBranches, protected, opts)
	if err != nil {
		return fmt.Errorf("failed to analyze branches: %w", err)
	}

	// Check if there are any stale branches
	if len(analysis.Stale) == 0 {
		ui.PrintNoStaleBranches(analysis)
		return nil
	}

	// Show stale branches
	ui.PrintStaleBranches(analysis.Stale)

	// Show summary
	ui.PrintSummary(analysis)

	// Dry run mode - exit before deletion
	if dryRun {
		ui.PrintDryRunMessage()
		return nil
	}

	// Ask for confirmation unless --force flag is set
	if !force {
		confirmed, err := ui.ConfirmDeletion(len(analysis.Stale))
		if err != nil {
			return fmt.Errorf("confirmation failed: %w", err)
		}
		if !confirmed {
			ui.PrintInfo("Aborted by user")
			return nil
		}
	}

	// Delete branches
	ui.PrintDeletionStart()

	deletedCount := 0
	failedCount := 0

	for _, branch := range analysis.Stale {
		err := git.DeleteBranch(branch, verbose)
		if err != nil {
			ui.PrintDeletionProgress(branch, false)
			failedCount++
			if verbose {
				fmt.Printf("Error: %v\n", err)
			}
		} else {
			ui.PrintDeletionProgress(branch, true)
			deletedCount++
		}
	}

	// Print final summary
	ui.PrintFinalSummary(deletedCount, failedCount)

	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
