// Package proc provides small helpers for running external commands.
package proc

import (
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Run runs bin with args under ctx. Output goes to os.Stderr unless quiet
// is set, in which case stdout and stderr are discarded.
func Run(ctx context.Context, bin string, args []string, quiet bool) error {
	cmd := exec.CommandContext(ctx, bin, args...)
	if quiet {
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
	} else {
		cmd.Stdout = os.Stderr
		cmd.Stderr = os.Stderr
	}
	return cmd.Run()
}

// TailLines returns the last n lines of s, for error messages.
func TailLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
