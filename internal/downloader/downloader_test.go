package downloader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildArgs(t *testing.T) {
	d := &Downloader{}
	args := d.buildArgs("https://example.com/watch?v=x", "/tmp/out")

	joined := strings.Join(args, " ")
	for _, want := range []string{
		"-f " + FormatExpr,
		"--no-playlist",
		"--write-info-json",
		"--print after_move:filepath",
		"--no-simulate",
		"https://example.com/watch?v=x",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("args missing %q:\n%s", want, joined)
		}
	}
	if !strings.Contains(joined, filepath.Join("/tmp/out", filenameTemplate)) {
		t.Errorf("args missing output template:\n%s", joined)
	}
	if strings.Contains(joined, "--cookies") {
		t.Error("unexpected --cookies without Cookies set")
	}
}

func TestBuildArgsCookiesAndFormat(t *testing.T) {
	d := &Downloader{Cookies: "cookies.txt", Format: "bestaudio/best"}
	args := d.buildArgs("u", ".")
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "--cookies cookies.txt") {
		t.Errorf("missing --cookies:\n%s", joined)
	}
	if !strings.Contains(joined, "-f bestaudio/best") {
		t.Errorf("missing format override:\n%s", joined)
	}
}

func TestBuildArgsRemoteComponents(t *testing.T) {
	d := &Downloader{RemoteComponents: "ejs:github"}
	joined := strings.Join(d.buildArgs("u", "."), " ")
	if !strings.Contains(joined, "--remote-components ejs:github") {
		t.Errorf("missing --remote-components:\n%s", joined)
	}

	empty := &Downloader{}
	if strings.Contains(strings.Join(empty.buildArgs("u", "."), " "), "--remote-components") {
		t.Error("unexpected --remote-components when unset")
	}
}

func TestParseFilepath(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "video [abc123].webm")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout := "[download]  50% of 1.00MiB\n" + f + "\n"
	got, err := parseFilepath(stdout, dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != f {
		t.Errorf("got %q, want %q", got, f)
	}
}

func TestParseFilepathMissing(t *testing.T) {
	if _, err := parseFilepath("", "/tmp"); err == nil {
		t.Error("expected error for empty stdout")
	}
	if _, err := parseFilepath("/nonexistent/file.webm", "/tmp"); err == nil {
		t.Error("expected error for nonexistent path")
	}
}

func TestParseFilepathPrefersExistingLine(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "song [id].webm")
	if err := os.WriteFile(real, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Progress noise after the real path must not win over it.
	stdout := real + "\n[download] 100% of 1.00MiB\ngarbage-line\n"
	got, err := parseFilepath(stdout, dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != real {
		t.Errorf("got %q, want %q", got, real)
	}
}
