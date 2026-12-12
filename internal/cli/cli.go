// Package cli builds the tubetap command-line interface on top of
// urfave/cli v3.
package cli

import (
	"context"
	"errors"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/blaze/tubetap/internal/config"
)

// Runner is invoked by the command action after flags are parsed and
// validated. It is the seam main uses to wire in the pipeline.
type Runner func(ctx context.Context, opts config.Options) error

// NewCommand returns the tubetap root command. Running it parses and
// validates the CLI, then calls run with the resolved options.
func NewCommand(version string, run Runner) *cli.Command {
	return &cli.Command{
		Name:      "tubetap",
		Usage:     "extract high-quality audio from YouTube videos (yt-dlp + ffmpeg)",
		Version:   version,
		ArgsUsage: "[<youtube-url> | <url-list-file>]...",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "out", Usage: "output directory for extracted audio", Value: "."},
			&cli.StringFlag{Name: "format", Usage: "audio output format (m4a, mp3, opus, flac, wav, ...)", Value: config.DefaultFormat},
			&cli.BoolFlag{Name: "keep-video", Usage: "keep the downloaded video file after audio extraction"},
			&cli.StringFlag{Name: "cookies", Usage: "Netscape cookies file passed to yt-dlp (when YouTube demands sign-in)"},
			&cli.StringFlag{Name: "remote-components", Usage: "yt-dlp remote components solver (ejs:github or ejs:npm; needs deno/node) to recover all formats"},
			&cli.BoolFlag{Name: "quiet", Usage: "suppress per-file progress output"},
		},
		// Suppress urfave's default "Incorrect Usage" dump (which would be
		// printed in addition to the error returned to the caller); show
		// help instead and let the caller print the error once.
		OnUsageError: func(ctx context.Context, cmd *cli.Command, err error, _ bool) error {
			_ = cli.ShowRootCommandHelp(cmd)
			return err
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			opts, err := resolve(cmd)
			if err != nil {
				return err
			}
			return run(ctx, opts)
		},
	}
}

// resolve maps parsed flags and positional args into Options. Positional
// args are the sole input: each is either a YouTube URL or a path to a file
// with one URL per line; at least one is required.
func resolve(cmd *cli.Command) (config.Options, error) {
	var opts config.Options
	opts.OutDir = cmd.String("out")
	opts.Format = normalizeFormat(cmd.String("format"))
	opts.KeepVideo = cmd.Bool("keep-video")
	opts.Cookies = cmd.String("cookies")
	opts.RemoteComponents = cmd.String("remote-components")
	opts.Quiet = cmd.Bool("quiet")

	opts.Targets = cmd.Args().Slice()
	if len(opts.Targets) == 0 {
		return opts, errors.New("at least one YouTube URL or URL list file is required")
	}
	return opts, nil
}

// normalizeFormat accepts "m4a", ".m4a", "M4A"; empty falls back to default.
func normalizeFormat(s string) string {
	s = strings.ToLower(strings.TrimPrefix(s, "."))
	if s == "" {
		return config.DefaultFormat
	}
	return s
}
