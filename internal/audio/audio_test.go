package audio

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCodecArgsCopyWhenCompatible(t *testing.T) {
	got := codecArgs("m4a", "aac")
	if len(got) != 2 || got[0] != "-c:a" || got[1] != "copy" {
		t.Errorf("expected stream copy for aac→m4a, got %v", got)
	}
}

func TestCodecArgsReencode(t *testing.T) {
	cases := map[string][]string{
		"mp3":  {"-c:a", "libmp3lame"},
		"opus": {"-c:a", "libopus"},
		"flac": {"-c:a", "flac"},
		"wav":  {"-c:a", "pcm_s16le"},
	}
	for format, want := range cases {
		got := codecArgs(format, "vorbis") // vorbis never copies into these
		if len(got) < 2 || got[0] != "-c:a" || got[1] != want[1] {
			t.Errorf("format %s: got %v, want codec %s", format, got, want[1])
		}
	}
}

// TestExtractRoundTrip generates a synthetic video with ffmpeg and extracts
// audio from it in two formats. Skipped when ffmpeg is not installed.
func TestExtractRoundTrip(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}

	dir := t.TempDir()
	video := filepath.Join(dir, "sample vid [abc123].mp4")

	// 1s of tone + black video, aac audio.
	gen := exec.Command("ffmpeg", "-y", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=1",
		"-f", "lavfi", "-i", "color=c=black:s=128x72:d=1",
		"-c:v", "libx264", "-c:a", "aac",
		"-shortest", video)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("generate sample video: %v\n%s", err, out)
	}

	ext := &Extractor{Quiet: true}
	for _, format := range []string{"m4a", "mp3", "opus"} {
		got, err := ext.Extract(context.Background(), video, dir, format)
		if err != nil {
			t.Fatalf("extract %s: %v", format, err)
		}
		want := filepath.Join(dir, "sample vid [abc123]."+format)
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
		if fi, err := os.Stat(want); err != nil || fi.Size() == 0 {
			t.Errorf("output %s missing or empty: %v", want, err)
		}
	}
}
