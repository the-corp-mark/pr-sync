package cmd

import (
	"bytes"
	"os/exec"
	"strconv"
)

// GitRunner abstracts git log calls for easier testing.
type GitRunner interface {
	Log(n int, format string, reverse bool) (string, error)
}

// RealGitRunner executes git commands.
type RealGitRunner struct{}

func (r *RealGitRunner) Log(n int, format string, reverse bool) (string, error) {
	args := []string{"log", "--pretty=format:" + format}
	if n > 0 {
		args = append(args, "-n", strconv.Itoa(n))
	}
	if reverse {
		args = append(args, "--reverse")
	}
	cmd := exec.Command("git", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return out.String(), nil
}
