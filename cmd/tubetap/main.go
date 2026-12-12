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
	if len(os.Args) == 2 && (os.Args[1] == "-version" || os.Args[1] == "--version") {
		fmt.Printf("tubetap %s\n", version)
		return
	}

	opts, err := cli.Parse(os.Args[1:], os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "tubetap:", err)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, opts); err != nil {
		fmt.Fprintln(os.Stderr, "tubetap:", err)
		os.Exit(1)
	}
}

// run executes the download→extract→tag pipeline for every target URL.
func run(ctx context.Context, opts config.Options) error {
	return pipeline.New(opts).Run(ctx, opts)
}
