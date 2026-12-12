// Command tubetap downloads YouTube videos with yt-dlp, extracts the
// highest-quality audio with ffmpeg, and tags the result.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/blaze/tubetap/internal/cli"
	"github.com/blaze/tubetap/internal/config"
	"github.com/blaze/tubetap/internal/pipeline"
)

// version is set at build time via -ldflags (see Makefile).
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd := cli.NewCommand(version, run)
	if err := cmd.Run(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "tubetap:", err)
		os.Exit(1)
	}
}

// run executes the download→extract→tag pipeline for every target URL.
func run(ctx context.Context, opts config.Options) error {
	return pipeline.New(opts).Run(ctx, opts)
}
