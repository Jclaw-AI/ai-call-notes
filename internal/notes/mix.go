package notes

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// MixInput is one per-participant track file and how far to delay it so all
// tracks share the call's timeline.
type MixInput struct {
	Path    string
	DelayMs int64
}

// Mixer combines per-participant tracks into one mono Ogg/Opus file at out.
// out already exists (empty, 0600) and must be overwritten in place.
type Mixer interface {
	Mix(ctx context.Context, out string, inputs []MixInput) error
}

// FFmpeg mixes with an ffmpeg binary: no shell, arguments only, bounded runtime.
// Path ("" = "ffmpeg" on PATH) is resolved on every mix, so installing ffmpeg
// later needs no API restart.
type FFmpeg struct {
	Path    string
	Timeout time.Duration
}

// NewFFmpeg returns a mixer for path ("" = ffmpeg on PATH) and whether the
// binary can currently be found.
func NewFFmpeg(path string) (*FFmpeg, error) {
	f := &FFmpeg{Path: path, Timeout: 10 * time.Minute}
	_, err := f.binary()
	return f, err
}

func (f *FFmpeg) binary() (string, error) {
	if f.Path == "" {
		return exec.LookPath("ffmpeg")
	}
	return exec.LookPath(f.Path)
}

// mixArgs builds the ffmpeg arguments. Each input is resampled onto its own
// timestamps (Opus DTX gaps become silence), delayed to its call offset and
// summed without normalization, then encoded as mono Opus.
func mixArgs(out string, inputs []MixInput) []string {
	args := []string{"-nostdin", "-hide_banner", "-loglevel", "error", "-y"}
	var graph, labels strings.Builder
	for i, in := range inputs {
		args = append(args, "-i", in.Path)
		fmt.Fprintf(&graph, "[%d:a]aresample=async=1:first_pts=0,adelay=delays=%d:all=1[a%d];", i, max(in.DelayMs, 0), i)
		fmt.Fprintf(&labels, "[a%d]", i)
	}
	fmt.Fprintf(&graph, "%samix=inputs=%d:duration=longest:dropout_transition=0:normalize=0[m]", labels.String(), len(inputs))
	return append(args, "-filter_complex", graph.String(), "-map", "[m]", "-ac", "1", "-ar", "48000",
		"-c:a", "libopus", "-b:a", "32k", "-application", "voip", "-vn", "-map_metadata", "-1", "-f", "ogg", out)
}

func (f *FFmpeg) Mix(ctx context.Context, out string, inputs []MixInput) error {
	if len(inputs) == 0 {
		return errors.New("no inputs")
	}
	timeout := f.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	bin, err := f.binary()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, bin, mixArgs(out, inputs)...)
	// ffmpeg diagnostics can contain file paths; they are discarded, never logged.
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, io.Discard, io.Discard
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/local/bin:/opt/homebrew/bin"}
	cmd.WaitDelay = 5 * time.Second
	return cmd.Run()
}

// Convert transcodes any audio file ffmpeg can read (m4a, mp3, wav, webm, …) into mono
// 16 kHz Ogg/Opus for transcription and playback. out is overwritten.
func (f *FFmpeg) Convert(ctx context.Context, in, out string) error {
	timeout := f.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	bin, err := f.binary()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, bin, "-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", in,
		"-vn", "-map_metadata", "-1", "-ac", "1", "-ar", "16000", "-c:a", "libopus", "-b:a", "24k", "-application", "voip", "-f", "ogg", out)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, io.Discard, io.Discard
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/local/bin:/opt/homebrew/bin"}
	cmd.WaitDelay = 5 * time.Second
	return cmd.Run()
}

// Duration reads a file's duration with ffprobe (next to the ffmpeg binary or on PATH).
func (f *FFmpeg) Duration(ctx context.Context, path string) (time.Duration, error) {
	bin, err := f.binary()
	if err != nil {
		return 0, err
	}
	probe := filepath.Join(filepath.Dir(bin), "ffprobe")
	if _, err = exec.LookPath(probe); err != nil {
		if probe, err = exec.LookPath("ffprobe"); err != nil {
			return 0, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, probe, "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", path)
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/local/bin:/opt/homebrew/bin"}
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	sec, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil || sec < 0 || sec > 24*3600 {
		return 0, errors.New("invalid duration")
	}
	return time.Duration(sec * float64(time.Second)), nil
}
