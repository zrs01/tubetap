// Package downloader wraps the yt-dlp CLI to fetch the best-quality
// video+audio stream for a YouTube URL.
package downloader

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// FormatExpr is the default yt-dlp format selection: best separate video
// and audio streams merged by ffmpeg, falling back to the best combined.
const FormatExpr = "bestvideo+bestaudio/best"

// filenameTemplate names downloaded files "<title> [<id>].<ext>" so bulk
// runs never overwrite each other.
const filenameTemplate = "%(title).200B [%(id)s].%(ext)s"

// Downloader shells out to yt-dlp.
type Downloader struct {
	// Bin is the yt-dlp executable (default "yt-dlp", resolved via PATH).
	Bin string
	// Cookies is an optional Netscape-format cookies file, passed to
	// yt-dlp with --cookies (needed when YouTube demands sign-in).
	Cookies string
	// RemoteComponents is passed to yt-dlp --remote-components (e.g.
	// "ejs:github") to enable JS challenge solvers; requires deno/node.
	RemoteComponents string
	// Format overrides the yt-dlp format selection expression.
	Format string
	// Quiet suppresses yt-dlp progress output on stderr.
	Quiet bool
}

// Download fetches url into dir and returns the absolute path of the
// downloaded media file (video+audio merged) plus the path of the
// info JSON written alongside it ("" if yt-dlp did not write one).
func (d *Downloader) Download(ctx context.Context, url, dir string) (videoPath, infoPath string, err error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", fmt.Errorf("create output dir: %w", err)
	}

	cmd := exec.CommandContext(ctx, d.bin(), d.buildArgs(url, dir)...)
	// Force UTF-8 on yt-dlp's stdio. On Windows, Python defaults to the
	// locale code page for pipes and silently drops characters it cannot
	// encode — which mangles non-ASCII paths in --print output.
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	if d.Quiet {
		cmd.Stderr = &stderr
	} else {
		cmd.Stderr = io.MultiWriter(&stderr, os.Stderr)
	}

	if err := cmd.Run(); err != nil {
		return "", "", fmt.Errorf("yt-dlp failed: %w\n%s", err, tailLines(stderr.String(), 10))
	}

	videoPath, err = parseFilepath(stdout.String(), dir)
	if err != nil {
		return "", "", err
	}
	return videoPath, infoJSONPath(videoPath), nil
}

// infoJSONPath returns the path yt-dlp's --write-info-json uses for the
// given media file: the base name with the extension replaced by
// ".info.json".
func infoJSONPath(videoPath string) string {
	ext := filepath.Ext(videoPath)
	return strings.TrimSuffix(videoPath, ext) + ".info.json"
}

// buildArgs assembles the yt-dlp argument list. Kept separate so it can be
// unit-tested without spawning a process.
func (d *Downloader) buildArgs(url, dir string) []string {
	format := d.Format
	if format == "" {
		format = FormatExpr
	}
	args := []string{
		"-f", format,
		"--no-playlist",
		"--newline",
		// The info JSON carries full metadata for tagging without a second,
		// separately flaky yt-dlp request.
		"--write-info-json",
		"-o", filepath.Join(dir, filenameTemplate),
		// --no-simulate makes --print emit the real post-merge path.
		"--no-simulate",
		"--print", "after_move:filepath",
	}
	if d.Cookies != "" {
		args = append(args, "--cookies", d.Cookies)
	}
	if d.RemoteComponents != "" {
		args = append(args, "--remote-components", d.RemoteComponents)
	}
	return append(args, url)
}

// parseFilepath extracts the downloaded file path from yt-dlp stdout,
// which may also contain progress noise. Candidate lines are checked from
// the last backwards; the first one that exists on disk wins.
func parseFilepath(stdout, dir string) (string, error) {
	var lines []string
	for _, line := range strings.Split(stdout, "\n") {
		if s := strings.TrimSpace(line); s != "" {
			lines = append(lines, s)
		}
	}
	if len(lines) == 0 {
		return "", fmt.Errorf("yt-dlp printed no output path")
	}
	for i := len(lines) - 1; i >= 0; i-- {
		p := lines[i]
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("yt-dlp reported %q but it does not exist", lines[len(lines)-1])
}

func (d *Downloader) bin() string {
	if d.Bin == "" {
		return "yt-dlp"
	}
	return d.Bin
}

// tailLines returns the last n lines of s, for error messages.
func tailLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
