package naming

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAudioName(t *testing.T) {
	cases := []struct {
		artist, song, ext, want string
	}{
		{"CCG", "我這樣愛你", "m4a", "CCG - 我這樣愛你.m4a"},
		{"Leon Lai", "Beyond The Rain", ".mp3", "Leon Lai - Beyond The Rain.mp3"},
		{"", "Solo Song", "m4a", "Solo Song.m4a"},
		{"Artist", "", "m4a", ""},
		{"", "", "m4a", ""},
		// Illegal characters become spaces; runs collapse; trailing dots trimmed.
		{`AC/DC: "Hello"?`, `Shot <through> time|`, "flac", "AC DC Hello - Shot through time.flac"},
	}
	for _, c := range cases {
		got := AudioName(c.artist, c.song, c.ext)
		if got != c.want {
			t.Errorf("AudioName(%q, %q, %q) = %q, want %q", c.artist, c.song, c.ext, got, c.want)
		}
	}
}

func TestUnique(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "CCG - Song.m4a")

	// Non-existing file: unchanged.
	if got := Unique(base); got != base {
		t.Errorf("got %q, want %q", got, base)
	}

	// Create it: next free name gets " (2)".
	if err := os.WriteFile(base, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Unique(base)
	want := filepath.Join(dir, "CCG - Song (2).m4a")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	// Occupy (2) as well.
	if err := os.WriteFile(want, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got = Unique(base)
	want3 := filepath.Join(dir, "CCG - Song (3).m4a")
	if got != want3 {
		t.Errorf("got %q, want %q", got, want3)
	}
}
