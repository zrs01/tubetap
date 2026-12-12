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
)

// version is set at build time via -ldflags (see Makefile).
var version = "dev"

func main() {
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

// run executes the download→extract→tag pipeline. Wired up in a later task;
// for now it reports the resolved configuration.
func run(ctx context.Context, opts config.Options) error {
	target := opts.URL
	if opts.BulkMode() {
		target = "bulk:" + opts.ListFile
	}
	fmt.Printf("tubetap %s\n  target:  %s\n  out dir: %s\n  format:  .%s\n  keep video: %v\n",
		version, target, opts.OutDir, opts.Format, opts.KeepVideo)
	return nil
}
