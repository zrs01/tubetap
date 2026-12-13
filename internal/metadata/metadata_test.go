package metadata

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeDate(t *testing.T) {
	cases := map[string]string{
		"20240115": "2024-01-15",
		"2024":     "2024",
		"":         "",
		"abc":      "abc",
	}
	for in, want := range cases {
		if got := normalizeDate(in); got != want {
			t.Errorf("normalizeDate(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTagArgsSkipsEmpty(t *testing.T) {
	got := tagArgs(Tags{Title: "Song", Date: "2024-01-15"})
	joined := strings.Join(got, " ")
	if !strings.Contains(joined, "title=Song") || !strings.Contains(joined, "date=2024-01-15") {
		t.Errorf("missing tags: %v", got)
	}
	if strings.Contains(joined, "artist=") || strings.Contains(joined, "album=") {
		t.Errorf("empty tags should be skipped: %v", got)
	}
	if strings.Contains(joined, "comment=") {
		t.Errorf("empty comment should be skipped: %v", got)
	}
}

func TestTagArgsComment(t *testing.T) {
	got := tagArgs(Tags{Title: "Song", Comment: "https://youtu.be/jNQXAC9IVRw"})
	joined := strings.Join(got, " ")
	if !strings.Contains(joined, "comment=https://youtu.be/jNQXAC9IVRw") {
		t.Errorf("missing comment tag: %v", got)
	}
}

func TestReadInfoJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "video.info.json")
	content := `{"title": "歌曲名", "channel": "陳uploader", "uploader": "up",
		"album": "", "upload_date": "20240305"}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	tags, err := ReadInfoJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Tags{Title: "歌曲名", Artist: "陳uploader", Date: "2024-03-05"}
	if tags != want {
		t.Errorf("got %+v, want %+v", tags, want)
	}
	if tags.IsEmpty() {
		t.Error("tags should not be empty")
	}
}

func TestSongTitle(t *testing.T) {
	cases := map[string]string{
		// CJK title marks delimit the work title.
		"《我這樣愛你》黎明｜CCG女聲翻唱｜經典粵語情歌": "我這樣愛你",
		"《但願人長久》MV 蘇軾古詞・續詞新曲":      "但願人長久",
		"「 songs title 」artist":    "songs title",
		// No delimiters: keep the full video title.
		"Me at the zoo":              "Me at the zoo",
		"Some Video (Official)":      "Some Video (Official)",
		"empty 《》 brackets fallback": "empty 《》 brackets fallback",
		"":                           "",
	}
	for in, want := range cases {
		if got := songTitle(in); got != want {
			t.Errorf("songTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTagsFromInfoUsesSongTitle(t *testing.T) {
	data := []byte(`{"title": "《我這樣愛你》黎明｜CCG女聲翻唱", "channel": "CCG", "upload_date": "20261110"}`)
	tags, err := tagsFromInfo(data)
	if err != nil {
		t.Fatal(err)
	}
	if tags.Title != "我這樣愛你" {
		t.Errorf("Title = %q, want 我這樣愛你", tags.Title)
	}
	if tags.Artist != "CCG" {
		t.Errorf("Artist = %q, want CCG", tags.Artist)
	}
}

func TestReadInfoJSONMissing(t *testing.T) {
	if _, err := ReadInfoJSON(filepath.Join(t.TempDir(), "nope.info.json")); err == nil {
		t.Error("expected error for missing file")
	}
}

func TestTagsIsEmpty(t *testing.T) {
	if !(Tags{}).IsEmpty() {
		t.Error("zero Tags should be empty")
	}
	if (Tags{Title: "x"}).IsEmpty() {
		t.Error("Tags with a title should not be empty")
	}
}

func TestFetchReturnsErrorWhenAllAttemptsFail(t *testing.T) {
	// A binary that cannot run must surface an error, not a silent nil.
	r := &Reader{Bin: "tubetap-no-such-binary", MaxFetchAttempts: 1}
	if _, err := r.Fetch(context.Background(), "https://youtu.be/x"); err == nil {
		t.Error("expected error when every attempt fails")
	}
}

// TestApplyRoundTrip tags a generated audio file and reads the tags back
// with ffprobe. Skipped when ffmpeg is not installed.
func TestApplyRoundTrip(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}

	dir := t.TempDir()
	audio := filepath.Join(dir, "track.m4a")
	gen := exec.Command("ffmpeg", "-y", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=1",
		"-c:a", "aac", audio)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("generate audio: %v\n%s", err, out)
	}

	tags := Tags{Title: "Test Tone", Artist: "Tubetap", Album: "Skeleton", Date: "2024-01-15",
		Comment: "https://www.youtube.com/watch?v=jNQXAC9IVRw"}
	if err := (&Tagger{Quiet: true}).Apply(context.Background(), audio, tags); err != nil {
		t.Fatal(err)
	}

	out, err := exec.Command("ffprobe", "-v", "error",
		"-show_entries", "format_tags=title,artist,album,date,comment",
		"-of", "default=nw=1", audio).CombinedOutput()
	if err != nil {
		t.Fatalf("ffprobe: %v\n%s", err, out)
	}
	got := string(out)
	for _, want := range []string{"title=Test Tone", "artist=Tubetap", "album=Skeleton", "date=2024-01-15",
		"comment=https://www.youtube.com/watch?v=jNQXAC9IVRw"} {
		if !strings.Contains(got, want) {
			t.Errorf("ffprobe output missing %q:\n%s", want, got)
		}
	}
}
