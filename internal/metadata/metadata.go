// Package metadata fetches video metadata via yt-dlp and applies it as
// audio tags (title, artist, album, date) using ffmpeg.
package metadata

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Tags are the ID3/Vorbis/MP4 atom fields written to the audio file.
type Tags struct {
	Title  string
	Artist string
	Album  string
	Date   string // YYYY-MM-DD or YYYY
}

// empty reports whether there is nothing to tag.
func (t Tags) empty() bool {
	return t.Title == "" && t.Artist == "" && t.Album == "" && t.Date == ""
}

// Reader fetches metadata for a YouTube URL by invoking yt-dlp -J.
type Reader struct {
	// Bin is the yt-dlp executable (default "yt-dlp").
	Bin string
}

// Fetch returns the metadata tags for url.
func (r *Reader) Fetch(ctx context.Context, url string) (Tags, error) {
	bin := r.Bin
	if bin == "" {
		bin = "yt-dlp"
	}
	cmd := exec.CommandContext(ctx, bin, "-J", "--no-playlist", url)
	// Force UTF-8 on yt-dlp's stdio (see downloader.Download): the Windows
	// locale code page would otherwise mangle non-ASCII metadata.
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return Tags{}, fmt.Errorf("yt-dlp -J failed: %w\n%s", err, tailLines(stderr.String(), 5))
	}

	var info struct {
		Title      string   `json:"title"`
		Channel    string   `json:"channel"`
		Uploader   string   `json:"uploader"`
		Artist     string   `json:"artist"`
		Album      string   `json:"album"`
		UploadDate string   `json:"upload_date"` // YYYYMMDD
		Tags       []string `json:"tags"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &info); err != nil {
		return Tags{}, fmt.Errorf("parse yt-dlp JSON: %w", err)
	}

	artist := firstNonEmpty(info.Artist, info.Channel, info.Uploader)
	return Tags{
		Title:  info.Title,
		Artist: artist,
		Album:  info.Album,
		Date:   normalizeDate(info.UploadDate),
	}, nil
}

// Tagger writes tags into an existing audio file by remuxing with ffmpeg
// (-c copy), which rewrites container metadata without re-encoding audio.
type Tagger struct {
	// Bin is the ffmpeg executable (default "ffmpeg").
	Bin string
	// Quiet suppresses ffmpeg output.
	Quiet bool
}

// Apply tags audioPath in place (via a temp file + rename).
func (t *Tagger) Apply(ctx context.Context, audioPath string, tags Tags) error {
	if tags.empty() {
		return nil
	}

	ext := filepath.Ext(audioPath)
	tmp := strings.TrimSuffix(audioPath, ext) + ".tubetap-tagging" + ext

	args := []string{"-y", "-hide_banner", "-loglevel", "error", "-i", audioPath, "-c", "copy"}
	args = append(args, tagArgs(tags)...)
	args = append(args, tmp)

	if err := t.run(ctx, args); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("ffmpeg tagging failed: %w", err)
	}

	// Rename over the original; Windows refuses to rename onto an existing
	// file, so remove it first.
	if err := os.Remove(audioPath); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("replace %s: %w", audioPath, err)
	}
	if err := os.Rename(tmp, audioPath); err != nil {
		return fmt.Errorf("rename tagged file: %w", err)
	}
	return nil
}

// tagArgs builds the -metadata arguments, skipping empty values.
func tagArgs(t Tags) []string {
	var args []string
	add := func(key, val string) {
		if val != "" {
			args = append(args, "-metadata", key+"="+val)
		}
	}
	add("title", t.Title)
	add("artist", t.Artist)
	add("album", t.Album)
	add("date", t.Date)
	return args
}

// normalizeDate converts yt-dlp's YYYYMMDD to YYYY-MM-DD; other values pass
// through unchanged (empty stays empty).
func normalizeDate(s string) string {
	if len(s) == 8 && isDigits(s) {
		return s[:4] + "-" + s[4:6] + "-" + s[6:]
	}
	return s
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func (t *Tagger) run(ctx context.Context, args []string) error {
	cmd := exec.CommandContext(ctx, t.bin(), args...)
	if t.Quiet {
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
	} else {
		cmd.Stdout = os.Stderr
		cmd.Stderr = os.Stderr
	}
	return cmd.Run()
}

func (t *Tagger) bin() string {
	if t.Bin == "" {
		return "ffmpeg"
	}
	return t.Bin
}

func tailLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
