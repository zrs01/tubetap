// Package audio extracts the highest-quality audio track from a downloaded
// video file using ffmpeg.
package audio

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Extractor shells out to ffmpeg/ffprobe.
type Extractor struct {
	// Bin is the ffmpeg executable (default "ffmpeg").
	Bin string
	// ProbeBin is the ffprobe executable (default "ffprobe").
	ProbeBin string
	// Quiet suppresses ffmpeg progress output.
	Quiet bool
}

// Extract writes the audio track of videoPath into outDir with the given
// container/extension (e.g. "m4a") and returns the output path. The output
// is named after the video file's base name.
//
// Strategy: if the source audio codec is already compatible with the target
// container, the stream is copied losslessly; otherwise it is re-encoded
// with a high-quality setting for that format.
func (e *Extractor) Extract(ctx context.Context, videoPath, outDir, format string) (string, error) {
	format = strings.ToLower(strings.TrimPrefix(format, "."))
	if format == "" {
		format = "m4a"
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}

	base := strings.TrimSuffix(filepath.Base(videoPath), filepath.Ext(videoPath))
	outPath := filepath.Join(outDir, base+"."+format)

	srcCodec, err := e.probeAudioCodec(ctx, videoPath)
	if err != nil {
		return "", err
	}

	args := []string{
		"-y", "-hide_banner", "-loglevel", "error",
		"-i", videoPath,
		"-vn",         // drop video
		"-map", "0:a", // keep audio (ffmpeg default selection)
	}
	args = append(args, codecArgs(format, srcCodec)...)
	args = append(args, outPath)

	if err := e.run(ctx, e.bin(), args); err != nil {
		return "", fmt.Errorf("ffmpeg extract failed: %w", err)
	}
	return outPath, nil
}

// probeAudioCodec returns the codec name of the first audio stream.
func (e *Extractor) probeAudioCodec(ctx context.Context, path string) (string, error) {
	probe := e.ProbeBin
	if probe == "" {
		probe = "ffprobe"
	}
	cmd := exec.CommandContext(ctx, probe,
		"-v", "error",
		"-select_streams", "a:0",
		"-show_entries", "stream=codec_name",
		"-of", "csv=p=0",
		path,
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("ffprobe failed on %s: %w\n%s", path, err, strings.TrimSpace(out.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// codecArgs returns ffmpeg audio-encoding arguments for the target format.
// Source codecs that fit the container losslessly are stream-copied.
func codecArgs(format, srcCodec string) []string {
	copyable := map[string][]string{
		"m4a":  {"aac", "mp4a"},
		"mp4":  {"aac", "mp4a"},
		"mp3":  {"mp3"},
		"opus": {"opus"},
		"ogg":  {"opus", "vorbis"},
		"flac": {"flac"},
		"mka":  {"opus", "vorbis", "flac", "truehd", "eac3"},
		"webm": {"opus", "vorbis"},
		"wav":  {"pcm_s16le", "pcm_s24le", "pcm_s32le", "pcm_f32le"},
	}
	for _, c := range copyable[format] {
		if strings.EqualFold(c, srcCodec) {
			return []string{"-c:a", "copy"}
		}
	}

	switch format {
	case "m4a", "mp4":
		return []string{"-c:a", "aac", "-b:a", "192k"}
	case "mp3":
		return []string{"-c:a", "libmp3lame", "-q:a", "2"} // VBR ~190 kbps
	case "opus", "ogg", "webm":
		return []string{"-c:a", "libopus", "-b:a", "160k"}
	case "flac":
		return []string{"-c:a", "flac"}
	case "wav":
		return []string{"-c:a", "pcm_s16le"}
	default:
		// Unknown container: let ffmpeg pick defaults, copy if possible.
		return []string{"-c:a", "copy"}
	}
}

func (e *Extractor) run(ctx context.Context, bin string, args []string) error {
	cmd := exec.CommandContext(ctx, bin, args...)
	if e.Quiet {
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
	} else {
		cmd.Stdout = os.Stderr
		cmd.Stderr = os.Stderr
	}
	return cmd.Run()
}

func (e *Extractor) bin() string {
	if e.Bin == "" {
		return "ffmpeg"
	}
	return e.Bin
}
