package batch

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadURLs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "urls.txt")
	content := "# my playlist\n" +
		"https://youtu.be/aaa\n" +
		"\n" +
		"  https://youtu.be/bbb  \n" +
		"https://youtu.be/aaa\n" +
		"watch?v=ccc\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := ReadURLs(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"https://youtu.be/aaa", "https://youtu.be/bbb", "watch?v=ccc"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestReadURLsErrors(t *testing.T) {
	if _, err := ReadURLs(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Error("expected error for missing file")
	}

	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(empty, []byte("# only comments\n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadURLs(empty); err == nil {
		t.Error("expected error for empty list")
	}
}
