package pipeline

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/blaze/tubetap/internal/config"
)

func TestResolveURLsMergesTargets(t *testing.T) {
	dir := t.TempDir()
	list1 := filepath.Join(dir, "a.txt")
	list2 := filepath.Join(dir, "b.txt")
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(list1, "# playlist\nhttps://a\n\nhttps://b\n")
	write(list2, "https://b\nhttps://c\n")

	app := &App{}
	urls, err := app.resolveURLs(config.Options{Targets: []string{
		"https://x", list1, "https://a", list2,
	}})
	if err != nil {
		t.Fatal(err)
	}
	// Order preserved across targets; duplicates dropped.
	want := []string{"https://x", "https://a", "https://b", "https://c"}
	if !reflect.DeepEqual(urls, want) {
		t.Errorf("got %v, want %v", urls, want)
	}
}

func TestResolveURLErrors(t *testing.T) {
	dir := t.TempDir()
	app := &App{}

	// Non-URL target that is not an existing file.
	if _, err := app.resolveURLs(config.Options{Targets: []string{filepath.Join(dir, "missing.txt")}}); err == nil {
		t.Error("expected error for missing list file")
	}

	// Existing but empty list file.
	empty := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(empty, []byte("# only comments\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := app.resolveURLs(config.Options{Targets: []string{empty}}); err == nil {
		t.Error("expected error for empty list file")
	}
}

func TestIsURL(t *testing.T) {
	cases := map[string]bool{
		"https://youtu.be/x":  true,
		"http://youtu.be/x":   true,
		"https://example.com": true,
		"playlist.txt":        false,
		"youtu.be/x":          false, // no scheme → treated as a file path
		"":                    false,
	}
	for in, want := range cases {
		if got := isURL(in); got != want {
			t.Errorf("isURL(%q) = %v, want %v", in, got, want)
		}
	}
}
