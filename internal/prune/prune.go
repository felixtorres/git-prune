package prune

import (
	"fmt"

	"github.com/felixtorres/git-prune/internal/git"
)

// BranchAnalysis holds the categorized branches
type BranchAnalysis struct {
	Protected []string
	Active    []string
	Stale     []string
}

// Options configures the pruning behavior
type Options struct {
	Remote       string
	MergedOnly   bool
	TargetBranch string // Used with MergedOnly
	Verbose      bool
}

// GetDefaultProtected returns the default list of protected branches
func GetDefaultProtected() []string {
	return []string{"main", "master", "develop", "staging", "production"}
}

// IsProtectedBranch checks if a branch should be protected from deletion
func IsProtectedBranch(branch string, protected []string) bool {
	for _, p := range protected {
		if branch == p {
			return true
		}
	}
	return false
}

// AnalyzeBranches categorizes local branches into protected, active, and stale
func AnalyzeBranches(localBranches []string, protected []string, opts Options) (*BranchAnalysis, error) {
	analysis := &BranchAnalysis{
		Protected: []string{},
		Active:    []string{},
		Stale:     []string{},
	}

	remote := opts.Remote
	if remote == "" {
		remote = "origin"
	}

	for _, branch := range localBranches {
		// Check if branch is protected
		if IsProtectedBranch(branch, protected) {
			analysis.Protected = append(analysis.Protected, branch)
			continue
		}

		// Check if branch exists on remote
		existsOnRemote, err := git.BranchExistsOnRemote(branch, remote)
		if err != nil {
			return nil, fmt.Errorf("failed to check remote for branch %s: %w", branch, err)
		}

		if existsOnRemote {
			analysis.Active = append(analysis.Active, branch)
		} else {
			// Branch doesn't exist on remote - candidate for deletion

			// If merged-only mode is enabled, check if branch is merged
			if opts.MergedOnly {
				targetBranch := opts.TargetBranch
				if targetBranch == "" {
					// Default to main or master
					targetBranch = "main"
					// Check if master exists
					existsMaster, _ := git.BranchExistsOnRemote("master", remote)
					if existsMaster {
						targetBranch = "master"
					}
				}

				isMerged, err := git.IsBranchMerged(branch, targetBranch)
				if err != nil {
					return nil, fmt.Errorf("failed to check if branch %s is merged: %w", branch, err)
				}

				if isMerged {
					analysis.Stale = append(analysis.Stale, branch)
				} else {
					// Not merged, treat as active to be safe
					analysis.Active = append(analysis.Active, branch)
				}
			} else {
				// Standard mode - all branches not on remote are stale
				analysis.Stale = append(analysis.Stale, branch)
			}
		}
	}

	return analysis, nil
}
