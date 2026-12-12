package cli

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/blaze/tubetap/internal/config"
)

// runCmd executes the command with the given argv (program name included)
// and returns the options captured by a stub runner.
func runCmd(t *testing.T, argv ...string) (config.Options, bool, error) {
	t.Helper()
	var (
		captured config.Options
		ran      bool
	)
	cmd := NewCommand("testversion", func(_ context.Context, opts config.Options) error {
		captured, ran = opts, true
		return nil
	})
	cmd.Writer = io.Discard
	cmd.ErrWriter = io.Discard
	err := cmd.Run(context.Background(), argv)
	return captured, ran, err
}

func TestSingleURL(t *testing.T) {
	opts, ran, err := runCmd(t, "tubetap", "-out", "music", "-format", ".MP3", "https://youtu.be/x")
	if err != nil {
		t.Fatal(err)
	}
	if !ran {
		t.Fatal("runner not invoked")
	}
	if opts.URL != "https://youtu.be/x" {
		t.Errorf("URL = %q", opts.URL)
	}
	if opts.Format != "mp3" {
		t.Errorf("format normalized to %q, want mp3", opts.Format)
	}
	if opts.OutDir != "music" {
		t.Errorf("OutDir = %q", opts.OutDir)
	}
}

func TestDefaults(t *testing.T) {
	opts, _, err := runCmd(t, "tubetap", "https://youtu.be/x")
	if err != nil {
		t.Fatal(err)
	}
	if opts.Format != config.DefaultFormat {
		t.Errorf("format = %q, want %q", opts.Format, config.DefaultFormat)
	}
	if opts.OutDir != "." {
		t.Errorf("OutDir = %q, want .", opts.OutDir)
	}
	if opts.BulkMode() {
		t.Error("unexpected bulk mode")
	}
}

func TestLongFlags(t *testing.T) {
	opts, _, err := runCmd(t, "tubetap", "--out", "/tmp/m", "--format", "opus",
		"--keep-video", "--cookies", "cookies.txt", "--quiet", "https://youtu.be/x")
	if err != nil {
		t.Fatal(err)
	}
	if opts.OutDir != "/tmp/m" || opts.Format != "opus" || !opts.KeepVideo ||
		opts.Cookies != "cookies.txt" || !opts.Quiet {
		t.Errorf("unexpected opts: %+v", opts)
	}
}

func TestListMode(t *testing.T) {
	opts, _, err := runCmd(t, "tubetap", "--list", "urls.txt", "--quiet")
	if err != nil {
		t.Fatal(err)
	}
	if !opts.BulkMode() || opts.ListFile != "urls.txt" || !opts.Quiet {
		t.Errorf("unexpected opts: %+v", opts)
	}
}

func TestValidationErrors(t *testing.T) {
	cases := [][]string{
		{"tubetap"},                           // no URL, no list
		{"tubetap", "--list", "f.txt", "url"}, // mutually exclusive
		{"tubetap", "a", "b"},                 // too many URLs
	}
	for _, argv := range cases {
		_, ran, err := runCmd(t, argv...)
		if err == nil {
			t.Errorf("expected error for %v", argv)
		}
		if ran {
			t.Errorf("runner should not run for %v", argv)
		}
	}
}

func TestVersionFlag(t *testing.T) {
	var sb strings.Builder
	cmd := NewCommand("testversion", func(context.Context, config.Options) error {
		t.Error("runner should not run for --version")
		return nil
	})
	cmd.Writer = &sb
	cmd.ErrWriter = io.Discard
	if err := cmd.Run(context.Background(), []string{"tubetap", "--version"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sb.String(), "testversion") {
		t.Errorf("version output = %q", sb.String())
	}
}
