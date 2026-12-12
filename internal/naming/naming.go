// Package naming builds filesystem-safe audio file names.
package naming

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AudioName builds "<artist> - <song>.<ext>" from the given parts,
// sanitized for the filesystem. When the artist is unknown the name is
// just "<song>.<ext>"; when the song is unknown it returns "" (caller keeps
// the existing name).
func AudioName(artist, song, ext string) string {
	artistS := sanitize(artist)
	songS := sanitize(song)

	var base string
	switch {
	case artistS != "" && songS != "":
		base = artistS + " - " + songS
	case songS != "":
		base = songS
	default:
		return ""
	}
	if ext != "" {
		base += "." + strings.TrimPrefix(ext, ".")
	}
	return base
}

// illegal reports whether r cannot appear in a Windows filename (we target
// the strictest common denominator).
func illegal(r rune) bool {
	return r < 0x20 || strings.ContainsRune(`\/:*?"<>|`, r)
}

// sanitize replaces filesystem-illegal characters and control codes with
// spaces, collapses runs of spaces, and trims spaces/dots (Windows strips
// trailing dots and spaces from names anyway).
func sanitize(s string) string {
	var b strings.Builder
	for _, r := range s {
		if illegal(r) {
			b.WriteRune(' ')
		} else {
			b.WriteRune(r)
		}
	}
	s = strings.Join(strings.Fields(b.String()), " ")
	return strings.TrimRight(strings.TrimRight(s, " "), ".")
}

// Unique returns path unchanged if it does not exist, otherwise a variant
// with " (2)", " (3)", … inserted before the extension. It does not create
// the file; callers must handle races if concurrent writers are possible.
func Unique(path string) string {
	if _, err := os.Lstat(path); err != nil {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Lstat(cand); err != nil {
			return cand
		}
	}
}
