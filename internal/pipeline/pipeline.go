// Package pipeline orchestrates the per-URL flow:
// fetch metadata → download (yt-dlp) → extract audio (ffmpeg) → tag → cleanup.
package pipeline

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/blaze/tubetap/internal/audio"
	"github.com/blaze/tubetap/internal/batch"
	"github.com/blaze/tubetap/internal/config"
	"github.com/blaze/tubetap/internal/downloader"
	"github.com/blaze/tubetap/internal/metadata"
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

// Run resolves the target URLs (single or bulk) and processes each one.
// In bulk mode a failing URL is reported and the run continues; the returned
// error is non-nil if any URL failed.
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
	// 1. Metadata (best-effort: tagging is skipped if unavailable).
	tags, err := a.MetaReader.Fetch(ctx, url)
	if err != nil {
		if !opts.Quiet {
			fmt.Fprintf(os.Stderr, "  warning: metadata fetch failed: %v\n", err)
		}
		tags = metadata.Tags{}
	}

	// 2. Download best video+audio.
	videoPath, err := a.Downloader.Download(ctx, url, opts.OutDir)
	if err != nil {
		return err
	}
	if !opts.Quiet {
		fmt.Fprintf(os.Stderr, "  downloaded: %s\n", videoPath)
	}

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

	// 5. Cleanup.
	if !opts.KeepVideo {
		if err := os.Remove(videoPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove video %s: %w", videoPath, err)
		}
	}
	return nil
}

// resolveURLs returns the single URL or the contents of the bulk list.
func (a *App) resolveURLs(opts config.Options) ([]string, error) {
	if opts.BulkMode() {
		return batch.ReadURLs(opts.ListFile)
	}
	return []string{opts.URL}, nil
}
