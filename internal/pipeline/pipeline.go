// Package pipeline orchestrates the per-URL flow:
// download (yt-dlp) → metadata → extract audio (ffmpeg) → tag → rename → cleanup.
package pipeline

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/blaze/tubetap/internal/audio"
	"github.com/blaze/tubetap/internal/batch"
	"github.com/blaze/tubetap/internal/config"
	"github.com/blaze/tubetap/internal/downloader"
	"github.com/blaze/tubetap/internal/metadata"
	"github.com/blaze/tubetap/internal/naming"
)

// App holds the collaborators used by a run.
type App struct {
	Downloader *downloader.Downloader
	Extractor  *audio.Extractor
	MetaReader *metadata.Reader
	Tagger     *metadata.Tagger
}

// New builds an App from CLI options.
func New(opts config.Options) *App {
	return &App{
		Downloader: &downloader.Downloader{Quiet: opts.Quiet, Cookies: opts.Cookies, RemoteComponents: opts.RemoteComponents},
		Extractor:  &audio.Extractor{Quiet: opts.Quiet},
		MetaReader: &metadata.Reader{},
		Tagger:     &metadata.Tagger{Quiet: opts.Quiet},
	}
}

// Run resolves the positional targets (URLs and/or URL list files, merged
// in order) and processes each URL. A failing URL is reported and the run
// continues; the returned error is non-nil if any URL failed.
func (a *App) Run(ctx context.Context, opts config.Options) error {
	urls, err := a.resolveURLs(opts)
	if err != nil {
		return err
	}

	var failed []string
	for i, url := range urls {
		if !opts.Quiet {
			fmt.Fprintf(os.Stderr, "[%d/%d] %s\n", i+1, len(urls), url)
		}
		if err := a.Process(ctx, opts, url); err != nil {
			fmt.Fprintf(os.Stderr, "  error: %v\n", err)
			failed = append(failed, url)
			continue
		}
	}

	if len(failed) > 0 {
		return fmt.Errorf("%d of %d URL(s) failed", len(failed), len(urls))
	}
	return nil
}

// Process runs the full pipeline for a single URL.
func (a *App) Process(ctx context.Context, opts config.Options, url string) error {
	// 1. Download best video+audio. yt-dlp also writes an info JSON next
	// to the file, which carries the metadata for tagging.
	videoPath, infoPath, err := a.Downloader.Download(ctx, url, opts.OutDir)
	if err != nil {
		return err
	}
	if !opts.Quiet {
		fmt.Fprintf(os.Stderr, "  downloaded: %s\n", videoPath)
	}

	// 2. Metadata (best-effort: tagging is skipped if unavailable).
	tags, err := a.readTags(ctx, url, infoPath)
	if err != nil && !opts.Quiet {
		fmt.Fprintf(os.Stderr, "  warning: metadata unavailable: %v\n", err)
	}
	// Record provenance: the source URL always ends up in the comment tag,
	// even when metadata was unavailable.
	tags.Comment = url

	// 3. Extract audio.
	audioPath, err := a.Extractor.Extract(ctx, videoPath, opts.OutDir, opts.Format)
	if err != nil {
		return err
	}
	if !opts.Quiet {
		fmt.Fprintf(os.Stderr, "  extracted:  %s\n", audioPath)
	}

	// 4. Tag (best-effort).
	if err := a.Tagger.Apply(ctx, audioPath, tags); err != nil && !opts.Quiet {
		fmt.Fprintf(os.Stderr, "  warning: tagging failed: %v\n", err)
	}

	// 5. Rename to "<artist> - <song>.<ext>". Skipped when the song name
	// cannot be determined (e.g. metadata unavailable), keeping the
	// video-based name.
	if name := naming.AudioName(tags.Artist, tags.Title, opts.Format); name != "" {
		target := naming.Unique(filepath.Join(opts.OutDir, name))
		if err := os.Rename(audioPath, target); err != nil {
			return fmt.Errorf("rename to %q: %w", filepath.Base(target), err)
		}
		audioPath = target
	}

	// 6. Cleanup: info JSON always; video unless --keep-video.
	if infoPath != "" {
		if err := os.Remove(infoPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove info json %s: %w", infoPath, err)
		}
	}
	if !opts.KeepVideo {
		if err := os.Remove(videoPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove video %s: %w", videoPath, err)
		}
	}
	if !opts.Quiet {
		fmt.Fprintf(os.Stderr, "  saved:      %s\n", filepath.Base(audioPath))
	}
	return nil
}

// readTags returns metadata tags, preferring the info JSON written by the
// download (no extra network request) and falling back to a retried
// yt-dlp -J call when it is missing, unreadable, or empty.
func (a *App) readTags(ctx context.Context, url, infoPath string) (metadata.Tags, error) {
	if infoPath != "" {
		if tags, err := metadata.ReadInfoJSON(infoPath); err == nil && !tags.IsEmpty() {
			return tags, nil
		}
	}
	return a.MetaReader.Fetch(ctx, url)
}

// resolveURLs merges the positional targets into one ordered, deduplicated
// URL list. Each target is either a YouTube URL or a path to a text file
// with one URL per line.
func (a *App) resolveURLs(opts config.Options) ([]string, error) {
	var urls []string
	for _, target := range opts.Targets {
		if isURL(target) {
			urls = append(urls, target)
			continue
		}
		fromFile, err := batch.ReadURLs(target)
		if err != nil {
			return nil, err
		}
		urls = append(urls, fromFile...)
	}
	return batch.Dedup(urls), nil
}

// isURL reports whether s looks like an http(s) URL; anything else is
// treated as a path to a URL list file.
func isURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}
