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
	"regexp"
	"strings"
	"time"
)

// Tags are the ID3/Vorbis/MP4 atom fields written to the audio file.
type Tags struct {
	Title  string
	Artist string
	Album  string
	Date   string // YYYY-MM-DD or YYYY
	// Comment carries the source URL (provenance). It is set by the
	// pipeline and does not count toward IsEmpty.
	Comment string
}

// empty reports whether there is nothing to tag.
func (t Tags) empty() bool {
	return t.Title == "" && t.Artist == "" && t.Album == "" && t.Date == ""
}

// IsEmpty reports whether there is nothing to tag.
func (t Tags) IsEmpty() bool { return t.empty() }

// Reader fetches metadata for a YouTube URL by invoking yt-dlp -J.
type Reader struct {
	// Bin is the yt-dlp executable (default "yt-dlp").
	Bin string
	// MaxFetchAttempts is how many times Fetch retries a failed yt-dlp -J
	// call before giving up (default 3). YouTube's bot check is
	// intermittent; retries recover most failures.
	MaxFetchAttempts int
}

// infoJSON is the subset of yt-dlp's info dictionary we care about.
type infoJSON struct {
	Title      string   `json:"title"`
	Channel    string   `json:"channel"`
	Uploader   string   `json:"uploader"`
	Artist     string   `json:"artist"`
	Album      string   `json:"album"`
	UploadDate string   `json:"upload_date"` // YYYYMMDD
	Tags       []string `json:"tags"`
}

// tagsFromInfo maps a yt-dlp info dictionary (JSON) onto Tags.
func tagsFromInfo(data []byte) (Tags, error) {
	var info infoJSON
	if err := json.Unmarshal(data, &info); err != nil {
		return Tags{}, fmt.Errorf("parse yt-dlp JSON: %w", err)
	}
	artist := firstNonEmpty(info.Artist, info.Channel, info.Uploader)
	return Tags{
		Title:  songTitle(info.Title),
		Artist: artist,
		Album:  info.Album,
		Date:   normalizeDate(info.UploadDate),
	}, nil
}

// songTitleRe matches work titles delimited by CJK title marks: 《…》 or 「…」.
var (
	songTitleRe1 = regexp.MustCompile(`《([^》]+)》`)
	songTitleRe2 = regexp.MustCompile(`「([^」]+)」`)
)

// songTitle extracts the song title from a video title. Music videos
// conventionally delimit the work title with 《》 (or 「」), e.g.
// "《我這樣愛你》黎明｜CCG女聲翻唱｜…" → "我這樣愛你". When no delimited
// segment exists, the original title is returned unchanged.
func songTitle(videoTitle string) string {
	for _, re := range []*regexp.Regexp{songTitleRe1, songTitleRe2} {
		if m := re.FindStringSubmatch(videoTitle); m != nil {
			if s := strings.TrimSpace(m[1]); s != "" {
				return s
			}
		}
	}
	return videoTitle
}

// ReadInfoJSON parses tags from a yt-dlp --write-info-json file.
func ReadInfoJSON(path string) (Tags, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Tags{}, fmt.Errorf("read info json: %w", err)
	}
	return tagsFromInfo(data)
}

// Fetch returns the metadata tags for url via a separate yt-dlp -J call.
// This is the fallback path: the primary source is the info JSON written
// alongside the download (see ReadInfoJSON), which needs no extra request.
func (r *Reader) Fetch(ctx context.Context, url string) (Tags, error) {
	attempts := r.MaxFetchAttempts
	if attempts < 1 {
		attempts = 3
	}
	var err error
	for i := 1; i <= attempts; i++ {
		tags, err := r.fetchOnce(ctx, url)
		if err == nil {
			return tags, nil
		}
		if i < attempts && !sleepCtx(ctx, time.Duration(i)*time.Second) {
			return Tags{}, ctx.Err()
		}
	}
	return Tags{}, err
}

func (r *Reader) fetchOnce(ctx context.Context, url string) (Tags, error) {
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
	return tagsFromInfo(stdout.Bytes())
}

// sleepCtx sleeps for d unless ctx is done first; reports whether it slept.
func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// Tagger writes tags into an existing audio file by remuxing with ffmpeg
// (-c copy), which rewrites container metadata without re-encoding audio.
type Tagger struct {
	// Bin is the ffmpeg executable (default "ffmpeg").
	Bin string
	// Quiet suppresses ffmpeg output.
	Quiet bool
}

// Apply tags audioPath in place (via a temp file + rename). Runs whenever
// there is something to write, including a comment-only tag.
func (t *Tagger) Apply(ctx context.Context, audioPath string, tags Tags) error {
	if tags.empty() && tags.Comment == "" {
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
	add("comment", t.Comment)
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
