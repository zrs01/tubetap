// Package config holds the resolved run-time options for tubetap.
package config

// Options is the fully parsed set of CLI options for one tubetap run.
type Options struct {
	// URL is a single YouTube URL given as a positional argument.
	URL string
	// ListFile is a text file with one YouTube URL per line (bulk mode).
	// Mutually exclusive with URL.
	ListFile string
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

// BulkMode reports whether URLs should be read from ListFile.
func (o Options) BulkMode() bool { return o.ListFile != "" }

// DefaultFormat is the audio format used when none is given.
const DefaultFormat = "m4a"
