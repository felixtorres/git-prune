package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// IsGitRepository checks if the current directory is inside a git repository
func IsGitRepository() (bool, error) {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			// Exit code 128 means not a git repo
			if exitErr.ExitCode() == 128 {
				return false, nil
			}
		}
		return false, err
	}
	return true, nil
}

// GetCurrentBranch returns the name of the currently checked out branch
func GetCurrentBranch() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}
	return strings.TrimSpace(out.String()), nil
}

// FetchAndPrune fetches from remote and prunes remote-tracking branches
func FetchAndPrune(remote string, verbose bool) error {
	args := []string{"fetch", "--prune"}
	if remote != "" {
		args = append(args, remote)
	} else {
		args = append(args, "--all")
	}

	cmd := exec.Command("git", args...)
	if verbose {
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to fetch and prune: %w\n%s", err, out.String())
		}
		fmt.Print(out.String())
	} else {
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to fetch and prune: %w", err)
		}
	}
	return nil
}

// GetLocalBranches returns a list of all local branch names
func GetLocalBranches() ([]string, error) {
	cmd := exec.Command("git", "branch", "--format=%(refname:short)")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to get local branches: %w", err)
	}

	branches := []string{}
	lines := strings.Split(out.String(), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			branches = append(branches, line)
		}
	}
	return branches, nil
}

// BranchExistsOnRemote checks if a branch exists on the specified remote
func BranchExistsOnRemote(branch, remote string) (bool, error) {
	ref := fmt.Sprintf("refs/remotes/%s/%s", remote, branch)
	cmd := exec.Command("git", "show-ref", "--verify", "--quiet", ref)
	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			// Exit code 1 means ref doesn't exist
			if exitErr.ExitCode() == 1 {
				return false, nil
			}
		}
		return false, fmt.Errorf("failed to check remote branch: %w", err)
	}
	return true, nil
}

// IsBranchMerged checks if a branch has been merged into the target branch
func IsBranchMerged(branch, targetBranch string) (bool, error) {
	// Get list of merged branches
	cmd := exec.Command("git", "branch", "--merged", targetBranch, "--format=%(refname:short)")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return false, fmt.Errorf("failed to check merged branches: %w", err)
	}

	merged := strings.Split(out.String(), "\n")
	for _, b := range merged {
		if strings.TrimSpace(b) == branch {
			return true, nil
		}
	}
	return false, nil
}

// DeleteBranch deletes a local branch
func DeleteBranch(branch string, verbose bool) error {
	cmd := exec.Command("git", "branch", "-D", branch)
	if verbose {
		var out bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &out
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to delete branch %s: %w\n%s", branch, err, out.String())
		}
		fmt.Print(out.String())
	} else {
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to delete branch %s: %w", branch, err)
		}
	}
	return nil
}
