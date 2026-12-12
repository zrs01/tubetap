// Package config holds the resolved run-time options for tubetap.
package config

// Options is the fully parsed set of CLI options for one tubetap run.
type Options struct {
	// Targets are the positional arguments: each is either a YouTube URL
	// or a path to a text file with one URL per line. All targets are
	// merged (in order, deduplicated) into the run's URL list.
	Targets []string
	// OutDir is the directory where audio files are written (default ".").
	OutDir string
	// Format is the audio output container/extension, e.g. "m4a", "mp3",
	// "opus", "flac". The leading dot is stripped; default "m4a".
	Format string
	// KeepVideo retains the intermediate video file after extraction.
	KeepVideo bool
	// Cookies is an optional Netscape cookies file passed to yt-dlp.
	Cookies string
	// RemoteComponents is passed to yt-dlp --remote-components, e.g.
	// "ejs:github" or "ejs:npm", to enable JS challenge solvers (needs
	// deno/node). Empty leaves yt-dlp defaults.
	RemoteComponents string
	// Quiet suppresses per-file progress output.
	Quiet bool
}

// DefaultFormat is the audio format used when none is given.
const DefaultFormat = "m4a"
