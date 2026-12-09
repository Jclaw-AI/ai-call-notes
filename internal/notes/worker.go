package notes

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func retryable(code string) bool { return code == codeProvider || code == codeInvalid }

// Run processes pending notes until ctx ends.
func (s *Service) Run(ctx context.Context) {
	s.recover()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		for ctx.Err() == nil && s.step(ctx) {
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-s.wake:
		}
	}
}

// recover returns notes interrupted by a process restart to the queue.
func (s *Service) recover() {
	notes, err := s.List()
	if err != nil {
		return
	}
	for _, n := range notes {
		if n.Status == "transcribing" || n.Status == "summarizing" {
			_, _ = s.update(n.ID, func(n *Note) error { n.Status = "pending"; return nil })
		}
	}
}

// step processes the oldest due note. It reports whether one was processed.
func (s *Service) step(ctx context.Context) bool {
	notes, err := s.List()
	if err != nil {
		return false
	}
	var next *Note
	now := s.now().Unix()
	for i := range notes {
		n := &notes[i]
		if n.Status == "pending" && n.NextAt <= now && (next == nil || n.Created < next.Created) {
			next = n
		}
	}
	if next == nil {
		return false
	}
	s.process(ctx, next.ID)
	return true
}

func (s *Service) process(ctx context.Context, id string) {
	n, err := s.update(id, func(n *Note) error { n.Status = "transcribing"; return nil })
	if err != nil {
		return
	}
	segs, startMs, err := s.transcript(ctx, n)
	if err != nil && ctx.Err() != nil {
		// Shutdown: recover() requeues the note after restart without spending an attempt.
		return
	}
	if err != nil {
		s.failure(id, codeOf(err))
		return
	}
	language := dominantLanguage(segs)
	if _, err = s.update(id, func(n *Note) error {
		n.Status, n.Transcript, n.SourceLanguage, n.StartMs = "summarizing", segs, language, startMs
		return nil
	}); err != nil {
		return
	}
	a, segs, state, err := s.analyse(ctx, n.Language, time.UnixMilli(startMs), segs, s.speakerLabels(n, segs))
	if err != nil && ctx.Err() != nil {
		return
	}
	if err != nil {
		s.failure(id, codeOf(err))
		return
	}
	_, _ = s.update(id, func(n *Note) error {
		n.Status, n.Error, n.Attempts, n.NextAt = "ready", "", 0, 0
		n.Transcript, n.TranslationState = segs, state
		setAnalysis(n, a)
		return nil
	})
}

// analyse writes the analysis and transcript translations in target. Only the analysis
// can fail; a translation failure is reported in the returned state.
func (s *Service) analyse(ctx context.Context, target string, start time.Time, segs []Segment, labels []string) (analysis, []Segment, string, error) {
	a := analysis{Tasks: []Task{}}
	if len(segs) > 0 {
		var err error
		if a, err = s.summarize(ctx, target, start, segs, labels); err != nil {
			return a, segs, "", err
		}
	}
	translated, state := s.translate(ctx, target, segs)
	if ctx.Err() != nil {
		return a, segs, "", ctx.Err()
	}
	return a, translated, state, nil
}

func setAnalysis(n *Note, a analysis) {
	n.Title, n.Headline, n.Summary, n.Tasks = a.Title, a.Headline, a.Summary, a.Tasks
	n.Decisions, n.Appointments, n.Figures, n.Questions = a.Decisions, a.Appointments, a.Figures, a.Questions
	n.empty()
}

func (s *Service) failure(id, code string) {
	log.Printf("notes: pipeline step failed: %s", code)
	_, _ = s.update(id, func(n *Note) error {
		n.Attempts++
		if retryable(code) && n.Attempts < 3 {
			n.Status = "pending"
			n.NextAt = s.now().Add(s.backoff[min(n.Attempts-1, len(s.backoff)-1)]).Unix()
			return nil
		}
		n.Status, n.Error = "failed", code
		return nil
	})
}

// speakerLabels names the other speaker of a room note by display name; nil otherwise.
func (s *Service) speakerLabels(n Note, segs []Segment) []string {
	if n.Kind != KindRoom || n.PeerName == "" {
		return nil
	}
	out := make([]string, len(segs))
	for i, seg := range segs {
		out[i] = seg.Speaker
		if seg.Speaker == speakerPeer {
			out[i] = n.PeerName
		}
	}
	return out
}

// transcript transcribes each speaker file once (shared by every note of a room) and
// merges segments by time into me/peer from the note owner's perspective. Upload notes
// have a single file whose segments are labelled "unknown". It also returns the
// recording start in Unix milliseconds.
func (s *Service) transcript(ctx context.Context, n Note) ([]Segment, int64, error) {
	cfg, err := s.providerConfig(sectionTranscription)
	if err != nil {
		return nil, 0, err
	}
	if len(n.Tracks) == 0 {
		return nil, 0, pipelineError(codeAudioMissing)
	}
	files := []track{}
	for _, id := range n.Tracks {
		a, err := s.loadTrack(id)
		if err != nil || filepath.Base(a.File) != a.File {
			return nil, 0, pipelineError(codeAudioMissing)
		}
		if !a.Transcribed {
			if _, err = os.Stat(s.audioPath(a.File)); err != nil {
				return nil, 0, pipelineError(codeAudioMissing)
			}
			s.measure(ctx, &a)
			if a.Measured && a.MeanDB < SilentDB {
				// Near-silent track (e.g. a muted microphone): nothing to transcribe.
				a.Transcribed, a.Segments = true, nil
			} else {
				if a.Segments, a.Language, err = s.transcribeFile(ctx, cfg, s.audioPath(a.File), s.cfg.TranscriptionLanguage); err != nil {
					return nil, 0, err
				}
				if a.Language == "" {
					a.Language = s.cfg.TranscriptionLanguage
				}
				a.Transcribed = true
			}
			if err = s.saveTrack(a); err != nil {
				return nil, 0, pipelineError(codeAudioMissing)
			}
		}
		files = append(files, a)
	}
	base := files[0].Start
	for _, a := range files {
		base = min(base, a.Start)
	}
	segs := []Segment{}
	for _, a := range files {
		speaker := speakerUnknown
		if n.Kind == KindRoom {
			speaker = speakerPeer
			if a.Participant == n.Owner {
				speaker = speakerMe
			}
		}
		offset := a.Start - base
		for _, r := range a.Segments {
			if r.End <= r.Start && a.End > a.Start {
				// Plain-json transcripts carry no timing: span the whole file.
				r.End = r.Start + (a.End - a.Start)
			}
			lang := r.Lang
			if lang == "" {
				lang = a.Language
			}
			segs = append(segs, Segment{Speaker: speaker, Start: offset + r.Start, End: offset + r.End, Text: r.Text, Lang: lang})
		}
	}
	spoken := false
	for _, seg := range segs {
		spoken = spoken || strings.TrimSpace(seg.Text) != ""
	}
	if !spoken {
		return nil, 0, pipelineError(codeNoSpeech)
	}
	sort.SliceStable(segs, func(i, j int) bool { return segs[i].Start < segs[j].Start })
	return segs, base, nil
}

// measure records a track's levels once (content-free diagnostics).
func (s *Service) measure(ctx context.Context, a *track) {
	if a.Measured || s.cfg.FFmpeg == nil {
		return
	}
	mean, peak, err := s.cfg.FFmpeg.Levels(ctx, s.audioPath(a.File))
	if err != nil {
		return
	}
	a.Measured, a.MeanDB, a.PeakDB = true, mean, peak
	log.Printf("notes: track levels dur_ms=%d rms_db=%.1f peak_db=%.1f muted_ms=%d silent=%t",
		max(a.End-a.Start, 0), mean, peak, a.MutedMs, mean < SilentDB)
}

// dominantLanguage is the source language covering the most transcript text.
func dominantLanguage(segs []Segment) string {
	weight := map[string]int{}
	for _, seg := range segs {
		if seg.Lang != "" {
			weight[seg.Lang] += len(seg.Text)
		}
	}
	language, best := "", 0
	for l, w := range weight {
		if w > best || (w == best && l < language) {
			language, best = l, w
		}
	}
	return language
}
