package gitcli

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

var (
	ErrNotInstalled = errors.New("git is not installed")
	ErrCloneFailed  = errors.New("git clone failed")
	ErrLogFailed    = errors.New("git log failed")
)

func IsInstalled() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// CurrentCommit returns the short (8 character) HEAD commit.
func CurrentCommit(ctx context.Context) (string, error) {
	if !IsInstalled() {
		return "", ErrNotInstalled
	}
	out, err := exec.CommandContext(ctx, "git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "", err
	}
	commit := strings.TrimSpace(string(out))
	if len(commit) > 8 {
		commit = commit[:8]
	}
	return commit, nil
}

// LinesChanged clones repo as a bare, blobless repository and sums the lines
// added and deleted by commits authored by the given emails.
func LinesChanged(ctx context.Context, login, token, repo string, emails []string) (uint32, error) {
	if !IsInstalled() {
		return 0, ErrNotInstalled
	}
	repoPath := strings.ReplaceAll(repo, "/", "_")
	repoURL := fmt.Sprintf("https://%s:%s@github.com/%s.git", login, token, repo)
	defer os.RemoveAll(repoPath)

	clone := exec.CommandContext(ctx, "git", "clone",
		"--bare",
		"--filter=blob:limit=1m",
		"--no-tags",
		"--single-branch",
		repoURL,
		repoPath,
	)
	if _, err := clone.Output(); err != nil {
		return 0, ErrCloneFailed
	}

	args := []string{"-C", repoPath, "log", "--numstat", "--pretty=tformat:"}
	for _, email := range emails {
		args = append(args, "--author", email)
	}
	out, err := exec.CommandContext(ctx, "git", args...).Output()
	if err != nil {
		return 0, ErrLogFailed
	}

	return parseNumstat(out), nil
}

func parseNumstat(out []byte) uint32 {
	var total uint64
	for _, line := range strings.Split(string(out), "\n") {
		if line == "" {
			continue
		}
		parts := strings.FieldsFunc(line, func(r rune) bool {
			return r == ' ' || r == '\t'
		})
		if len(parts) < 2 {
			continue
		}
		additions, _ := strconv.ParseUint(parts[0], 10, 32)
		deletions, _ := strconv.ParseUint(parts[1], 10, 32)
		total += additions + deletions
	}
	if total > math.MaxUint32 {
		return math.MaxUint32
	}
	return uint32(total)
}
