package notes

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"time"
)

// Track level diagnostics (content-free): every track is measured once (ffmpeg
// volumedetect) before transcription. Near-silent tracks (e.g. a muted microphone) are not
// sent to the transcription provider.

// SilentDB is the RMS level (dBFS) below which a track counts as near-silent.
const SilentDB = -70.0

// Meter measures a file's mean (RMS) and peak level in dBFS.
type Meter interface {
	Levels(ctx context.Context, path string) (meanDB, peakDB float64, err error)
}

var (
	meanPattern = regexp.MustCompile(`mean_volume:\s*(-?[0-9.]+|-inf) dB`)
	peakPattern = regexp.MustCompile(`max_volume:\s*(-?[0-9.]+|-inf) dB`)
)

// parseVolume reads ffmpeg volumedetect output. -inf (all zeros) is reported as -120 dB.
func parseVolume(out string) (mean, peak float64, ok bool) {
	num := func(m []string) (float64, bool) {
		if m == nil {
			return 0, false
		}
		if m[1] == "-inf" {
			return -120, true
		}
		v, err := strconv.ParseFloat(m[1], 64)
		return v, err == nil
	}
	mean, ok1 := num(meanPattern.FindStringSubmatch(out))
	peak, ok2 := num(peakPattern.FindStringSubmatch(out))
	return mean, peak, ok1 && ok2
}

// Levels runs ffmpeg volumedetect. Its output (which may contain paths) is parsed for the
// two numbers only and never logged.
func (f *FFmpeg) Levels(ctx context.Context, path string) (float64, float64, error) {
	bin, err := f.binary()
	if err != nil {
		return 0, 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, bin, "-nostdin", "-hide_banner", "-nostats", "-i", path, "-af", "volumedetect", "-vn", "-f", "null", "-")
	cmd.Stdin, cmd.Stdout = nil, io.Discard
	cmd.Stderr = &limitedWriter{buf: &stderr, max: 64 << 10}
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/local/bin:/opt/homebrew/bin"}
	cmd.WaitDelay = 5 * time.Second
	if err = cmd.Run(); err != nil {
		return 0, 0, err
	}
	mean, peak, ok := parseVolume(stderr.String())
	if !ok {
		return 0, 0, errors.New("no levels")
	}
	return mean, peak, nil
}

type limitedWriter struct {
	buf *bytes.Buffer
	max int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if room := w.max - w.buf.Len(); room > 0 {
		w.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}
