// Package cli parses command-line arguments into config.Options.
package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/blaze/tubetap/internal/config"
)

// Parse validates args and returns the run options. On usage errors it
// prints usage to out and returns a descriptive error.
func Parse(args []string, out io.Writer) (config.Options, error) {
	fs := flag.NewFlagSet("tubetap", flag.ContinueOnError)
	fs.SetOutput(out)

	var opts config.Options
	fs.StringVar(&opts.OutDir, "out", ".", "output directory for extracted audio")
	fs.StringVar(&opts.Format, "format", config.DefaultFormat, "audio output format (m4a, mp3, opus, flac, ...)")
	fs.StringVar(&opts.ListFile, "list", "", "bulk mode: text file with one YouTube URL per line")
	fs.BoolVar(&opts.KeepVideo, "keep-video", false, "keep the downloaded video file after audio extraction")
	fs.StringVar(&opts.Cookies, "cookies", "", "Netscape cookies file passed to yt-dlp (when YouTube demands sign-in)")
	fs.BoolVar(&opts.Quiet, "quiet", false, "suppress per-file progress output")

	fs.Usage = func() {
		fmt.Fprintf(out, "tubetap — extract high-quality audio from YouTube videos.\n\n")
		fmt.Fprintf(out, "Usage:\n")
		fmt.Fprintf(out, "  tubetap [flags] <youtube-url>\n")
		fmt.Fprintf(out, "  tubetap [flags] -list <urls.txt>\n\n")
		fmt.Fprintf(out, "Flags:\n")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return opts, err
	}

	rest := fs.Args()
	switch {
	case opts.BulkMode() && len(rest) > 0:
		return opts, fmt.Errorf("-list and a positional URL are mutually exclusive")
	case !opts.BulkMode() && len(rest) == 0:
		fs.Usage()
		return opts, fmt.Errorf("a YouTube URL is required (or pass -list <file>)")
	case len(rest) > 1:
		return opts, fmt.Errorf("expected at most one URL argument, got %d", len(rest))
	}
	if len(rest) == 1 {
		opts.URL = rest[0]
	}

	// Normalize format: "m4a", ".m4a", "M4A" are all accepted.
	opts.Format = strings.ToLower(strings.TrimPrefix(opts.Format, "."))
	if opts.Format == "" {
		opts.Format = config.DefaultFormat
	}

	return opts, nil
}
