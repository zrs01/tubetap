package cli

import (
	"io"
	"strings"
	"testing"

	"github.com/blaze/tubetap/internal/config"
)

func TestParseSingleURL(t *testing.T) {
	opts, err := Parse([]string{"-out", "music", "-format", ".MP3", "https://youtu.be/x"}, io.Discard)
	if err != nil {
		t.Fatal(err)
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

func TestParseDefaults(t *testing.T) {
	opts, err := Parse([]string{"https://youtu.be/x"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Format != config.DefaultFormat {
		t.Errorf("format = %q, want %q", opts.Format, config.DefaultFormat)
	}
	if opts.OutDir != "." {
		t.Errorf("OutDir = %q, want .", opts.OutDir)
	}
}

func TestParseList(t *testing.T) {
	opts, err := Parse([]string{"-list", "urls.txt", "-quiet"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if !opts.BulkMode() || opts.ListFile != "urls.txt" || !opts.Quiet {
		t.Errorf("unexpected opts: %+v", opts)
	}
}

func TestParseErrors(t *testing.T) {
	cases := [][]string{
		{},                        // no URL, no list
		{"-list", "f.txt", "url"}, // mutually exclusive
		{"a", "b"},                // too many URLs
	}
	for _, args := range cases {
		if _, err := Parse(args, io.Discard); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}

func TestParseUsage(t *testing.T) {
	var sb strings.Builder
	_, err := Parse(nil, &sb)
	if err == nil {
		t.Fatal("expected usage error")
	}
	if !strings.Contains(sb.String(), "Usage:") {
		t.Errorf("usage not printed:\n%s", sb.String())
	}
}
