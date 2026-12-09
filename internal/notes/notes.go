// Package notes turns recordings into notes: transcript, summary, decisions, to-dos,
// appointments, key figures and open questions. Audio, transcripts and provider keys are
// never logged.
package notes

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Config is the service configuration. Transcription and LLM are independent
// OpenAI-compatible endpoints.
type Config struct {
	Transcription ProviderConfig
	LLM           ProviderConfig
	// TranscriptionLanguage forces a transcription language (ja, en, zh, …); "" = auto.
	TranscriptionLanguage string
	// Language is the default note language (ja, en, zh, zh-Hant).
	Language string
	// Zone resolves relative dates ("tomorrow at 3") in analyses. Default Asia/Tokyo.
	Zone *time.Location
	// FFmpeg converts uploads, measures levels and mixes room recordings.
	FFmpeg *FFmpeg
}

// Segment Text is always the original transcription. Lang is its source language when
// known; Translation is Text in the note language, present only when Lang differs from it
// and translation succeeded (see translate.go).
type Segment struct {
	Speaker     string `json:"speaker"`
	Start       int64  `json:"start_ms"`
	End         int64  `json:"end_ms"`
	Text        string `json:"text"`
	Lang        string `json:"lang,omitempty"`
	Translation string `json:"translation,omitempty"`
}

// Speaker labels: relative to the note owner ("me", "peer"), or "unknown" when the
// recording has no separated speakers (an uploaded file).
const (
	speakerMe      = "me"
	speakerPeer    = "peer"
	speakerUnknown = "unknown"
)

// Task Owner is relative to the note owner: me, peer, both or unknown.
type Task struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Owner    string `json:"owner,omitempty"`
	DueText  string `json:"due_text,omitempty"`
	DueDate  string `json:"due_date,omitempty"`
	Done     bool   `json:"done"`
	Evidence *int64 `json:"evidence_ms,omitempty"`
}
type Decision struct {
	Text     string `json:"text"`
	Evidence *int64 `json:"evidence_ms,omitempty"`
}
type Appointment struct {
	ID       string `json:"id,omitempty"`
	What     string `json:"what"`
	When     string `json:"when_text"`
	StartsAt string `json:"starts_at,omitempty"`
	Place    string `json:"place,omitempty"`
	Evidence *int64 `json:"evidence_ms,omitempty"`
}
type Figure struct {
	Label    string `json:"label"`
	Value    string `json:"value"`
	Evidence *int64 `json:"evidence_ms,omitempty"`
}
type Question struct {
	Text     string `json:"text"`
	Owner    string `json:"owner,omitempty"`
	Evidence *int64 `json:"evidence_ms,omitempty"`
}

// analysis is the validated LLM output for one note.
type analysis struct {
	Title, Headline, Summary string
	Decisions                []Decision
	Tasks                    []Task
	Appointments             []Appointment
	Figures                  []Figure
	Questions                []Question
}

// Note kinds.
const (
	KindUpload = "upload" // one uploaded or browser-recorded file, speakers not separated
	KindRoom   = "room"   // a consented two-party LiveKit room: one note per participant
)

// Note is one owner's note of a recording.
type Note struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Room     string `json:"room,omitempty"`
	Owner    string `json:"owner,omitempty"` // room: the owner's participant identity
	Name     string `json:"name,omitempty"`  // room: the owner's display name
	Peer     string `json:"peer,omitempty"`  // room: the other participant's identity
	PeerName string `json:"peer_name,omitempty"`
	Label    string `json:"label,omitempty"` // upload: user-supplied label (file name)
	Created  int64  `json:"created_at"`
	StartMs  int64  `json:"start_ms"` // recording start, Unix ms
	Seconds  int64  `json:"duration_s"`
	// Status: pending, transcribing, summarizing, ready, failed.
	Status   string `json:"status"`
	Error    string `json:"error,omitempty"`
	Attempts int    `json:"attempts"`
	NextAt   int64  `json:"next_at"`
	// Language is the language the analysis is written in; SourceLanguage the dominant
	// spoken language.
	Language         string        `json:"language"`
	SourceLanguage   string        `json:"source_language,omitempty"`
	TranslationState string        `json:"translation_state,omitempty"`
	Transcript       []Segment     `json:"transcript"`
	Title            string        `json:"title"`
	Headline         string        `json:"headline,omitempty"`
	Summary          string        `json:"summary"`
	Decisions        []Decision    `json:"decisions"`
	Tasks            []Task        `json:"tasks"`
	Appointments     []Appointment `json:"appointments"`
	Figures          []Figure      `json:"figures"`
	Questions        []Question    `json:"open_questions"`
	Tracks           []string      `json:"tracks"`             // per-speaker audio ids
	Playback         string        `json:"playback,omitempty"` // audio id of the file to play
}

// track is one audio file: an upload, a participant track, or a room's mixed file.
type track struct {
	ID          string       `json:"id"`
	Participant string       `json:"participant,omitempty"`
	File        string       `json:"file"`
	Start       int64        `json:"start_ms"`
	End         int64        `json:"end_ms"`
	Created     int64        `json:"created_at"`
	Transcribed bool         `json:"transcribed"`
	Language    string       `json:"language,omitempty"`
	Segments    []rawSegment `json:"segments,omitempty"`
	Measured    bool         `json:"measured,omitempty"`
	MeanDB      float64      `json:"mean_db,omitempty"`
	PeakDB      float64      `json:"peak_db,omitempty"`
	MutedMs     int64        `json:"muted_ms,omitempty"`
}

// rawSegment times are milliseconds relative to the start of its own audio file.
type rawSegment struct {
	Start int64  `json:"s"`
	End   int64  `json:"e"`
	Text  string `json:"t"`
	Lang  string `json:"l,omitempty"`
}

// ErrNotFound is returned for unknown notes.
var ErrNotFound = errors.New("not_found")

var errGone = ErrNotFound

// Service owns the data directory: notes/*.json, tracks/*.json and audio/*.ogg.
type Service struct {
	cfg     Config
	dir     string
	mu      sync.Mutex
	client  *http.Client
	now     func() time.Time
	backoff []time.Duration
	wake    chan struct{}
}

// New opens (and creates) the data directory.
func New(dir string, cfg Config) (*Service, error) {
	if cfg.Zone == nil {
		cfg.Zone = time.FixedZone("Asia/Tokyo", 9*3600)
	}
	if !ValidLanguage(cfg.Language) {
		cfg.Language = "ja"
	}
	for _, sub := range []string{"notes", "tracks", "audio", "tmp"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0700); err != nil {
			return nil, err
		}
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &Service{cfg: cfg, dir: dir, client: client, now: time.Now,
		backoff: []time.Duration{30 * time.Second, 2 * time.Minute}, wake: make(chan struct{}, 1)}, nil
}

func (s *Service) zone() *time.Location { return s.cfg.Zone }

// Language is the default note language.
func (s *Service) Language() string { return s.cfg.Language }

// Providers reports which providers are configured (for the UI).
func (s *Service) Providers() (transcription, llm bool) {
	return s.cfg.Transcription.Configured(), s.cfg.LLM.Configured()
}

func token() string {
	b := make([]byte, 18)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func taskID() string { return token()[:16] }

// validID accepts only identifiers this service generates (no path separators).
func validID(id string) bool {
	if len(id) < 8 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func (s *Service) audioPath(file string) string { return filepath.Join(s.dir, "audio", file) }

// ---- storage: one JSON file per record, written atomically, guarded by s.mu ----

func (s *Service) path(kind, id string) string { return filepath.Join(s.dir, kind, id+".json") }

func (s *Service) write(kind, id string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Join(s.dir, "tmp"), "w-*")
	if err != nil {
		return err
	}
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), s.path(kind, id))
}

func read[T any](s *Service, kind, id string) (out T, err error) {
	if !validID(id) {
		return out, errGone
	}
	raw, err := os.ReadFile(s.path(kind, id))
	if errors.Is(err, os.ErrNotExist) {
		return out, errGone
	}
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(raw, &out)
	return
}

func list[T any](s *Service, kind string) ([]T, error) {
	entries, err := os.ReadDir(filepath.Join(s.dir, kind))
	if err != nil {
		return nil, err
	}
	out := []T{}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		v, err := read[T](s, kind, id)
		if err != nil {
			continue
		}
		out = append(out, v)
	}
	return out, nil
}

// update re-reads a note under the lock so a concurrent deletion wins.
func (s *Service) update(id string, fn func(*Note) error) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, err := read[Note](s, "notes", id)
	if err != nil {
		return n, err
	}
	if err = fn(&n); err != nil {
		return n, err
	}
	return n, s.write("notes", id, n)
}

func (s *Service) loadTrack(id string) (track, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return read[track](s, "tracks", id)
}

func (s *Service) saveTrack(t track) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Stat(s.path("tracks", t.ID)); err != nil {
		return errGone
	}
	return s.write("tracks", t.ID, t)
}

func (s *Service) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// ---- public API ----

// Get returns one note.
func (s *Service) Get(id string) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return read[Note](s, "notes", id)
}

// List returns all notes, newest first.
func (s *Service) List() ([]Note, error) {
	s.mu.Lock()
	notes, err := list[Note](s, "notes")
	s.mu.Unlock()
	sort.Slice(notes, func(i, j int) bool { return notes[i].Created > notes[j].Created })
	return notes, err
}

// AudioFile returns the playable audio file of a note.
func (s *Service) AudioFile(id string) (string, error) {
	n, err := s.Get(id)
	if err != nil {
		return "", err
	}
	if n.Playback == "" {
		return "", errGone
	}
	t, err := s.loadTrack(n.Playback)
	if err != nil || filepath.Base(t.File) != t.File {
		return "", errGone
	}
	return s.audioPath(t.File), nil
}

// Delete removes a note, then every audio file no other note references.
func (s *Service) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := read[Note](s, "notes", id); err != nil {
		return err
	}
	if err := os.Remove(s.path("notes", id)); err != nil {
		return err
	}
	return s.pruneLocked()
}

// pruneLocked deletes tracks (and their audio) that no note references.
func (s *Service) pruneLocked() error {
	notes, err := list[Note](s, "notes")
	if err != nil {
		return err
	}
	used := map[string]bool{}
	for _, n := range notes {
		for _, t := range n.Tracks {
			used[t] = true
		}
		used[n.Playback] = true
	}
	tracks, err := list[track](s, "tracks")
	if err != nil {
		return err
	}
	for _, t := range tracks {
		if used[t.ID] {
			continue
		}
		if filepath.Base(t.File) == t.File && t.File != "" {
			_ = os.Remove(s.audioPath(t.File))
		}
		_ = os.Remove(s.path("tracks", t.ID))
	}
	return nil
}

// AddUpload stores an uploaded audio file (any format ffmpeg reads) and queues its note.
// The source file is removed. language is the note language ("" = default).
func (s *Service) AddUpload(ctx context.Context, src, label, language string, started time.Time) (Note, error) {
	defer os.Remove(src)
	if language == "" {
		language = s.cfg.Language
	}
	if !ValidLanguage(language) {
		return Note{}, pipelineError("invalid_language")
	}
	if s.cfg.FFmpeg == nil {
		return Note{}, pipelineError("ffmpeg_missing")
	}
	file := token() + ".ogg"
	if err := s.cfg.FFmpeg.Convert(ctx, src, s.audioPath(file)); err != nil {
		_ = os.Remove(s.audioPath(file))
		return Note{}, pipelineError("invalid_audio")
	}
	now := s.now()
	if started.IsZero() {
		started = now
	}
	t := track{ID: token(), File: file, Start: started.UnixMilli(), Created: now.Unix()}
	if d, err := s.cfg.FFmpeg.Duration(ctx, s.audioPath(file)); err == nil {
		t.End = t.Start + d.Milliseconds()
	}
	n := Note{ID: token(), Kind: KindUpload, Label: label, Created: now.Unix(), StartMs: t.Start, Seconds: (t.End - t.Start) / 1000,
		Status: "pending", Language: language, Tracks: []string{t.ID}, Playback: t.ID}
	n.empty()
	s.mu.Lock()
	err := s.write("tracks", t.ID, t)
	if err == nil {
		err = s.write("notes", n.ID, n)
	}
	s.mu.Unlock()
	if err != nil {
		_ = os.Remove(s.audioPath(file))
		return Note{}, err
	}
	s.signal()
	return n, nil
}

// Participant is one consenting participant of a recorded room.
type Participant struct{ ID, Name string }

// RoomTrack is one recorded participant track file, written by the recorder into AudioDir.
type RoomTrack struct {
	Participant string
	File        string
	Start, End  int64
	MutedMs     int64
}

// AddRoom creates one note per participant from the tracks of a finished recording
// (every participant consented; see the rooms package) and mixes a playback file.
func (s *Service) AddRoom(ctx context.Context, room string, people []Participant, tracks []RoomTrack, language string) ([]Note, error) {
	if !ValidLanguage(language) {
		language = s.cfg.Language
	}
	now := s.now()
	rows, ids := []track{}, []string{}
	var first, last int64
	for _, rt := range tracks {
		if filepath.Base(rt.File) != rt.File || rt.File == "" {
			continue
		}
		if _, err := os.Stat(s.audioPath(rt.File)); err != nil {
			continue
		}
		t := track{ID: token(), Participant: rt.Participant, File: rt.File, Start: rt.Start, End: rt.End, Created: now.Unix(), MutedMs: rt.MutedMs}
		rows, ids = append(rows, t), append(ids, t.ID)
		if first == 0 || t.Start < first {
			first = t.Start
		}
		last = max(last, t.End)
	}
	if len(rows) == 0 {
		return nil, pipelineError(codeAudioGone)
	}
	playback := ""
	if s.cfg.FFmpeg != nil {
		inputs := []MixInput{}
		for _, t := range rows {
			inputs = append(inputs, MixInput{Path: s.audioPath(t.File), DelayMs: t.Start - first})
		}
		mixed := token() + ".ogg"
		if err := s.cfg.FFmpeg.Mix(ctx, s.audioPath(mixed), inputs); err == nil {
			m := track{ID: token(), File: mixed, Start: first, End: last, Created: now.Unix(), Transcribed: true}
			rows, playback = append(rows, m), m.ID
		} else {
			log.Print("notes: audio mix unavailable")
			_ = os.Remove(s.audioPath(mixed))
		}
	}
	names := map[string]string{}
	for _, p := range people {
		names[p.ID] = p.Name
	}
	created := []Note{}
	for _, p := range people {
		peer := ""
		for _, o := range people {
			if o.ID != p.ID {
				peer = o.ID
			}
		}
		n := Note{ID: token(), Kind: KindRoom, Room: room, Owner: p.ID, Name: p.Name, Peer: peer, PeerName: names[peer],
			Created: now.Unix(), StartMs: first, Seconds: (last - first) / 1000, Status: "pending", Language: language,
			Tracks: ids, Playback: playback}
		n.empty()
		created = append(created, n)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range rows {
		if err := s.write("tracks", t.ID, t); err != nil {
			return nil, err
		}
	}
	for _, n := range created {
		if err := s.write("notes", n.ID, n); err != nil {
			return nil, err
		}
	}
	s.signal()
	return created, nil
}

// AudioDir is where room recordings must be written.
func (s *Service) AudioDir() string { return filepath.Join(s.dir, "audio") }

// empty sets non-nil slices so clients always get arrays.
func (n *Note) empty() {
	if n.Transcript == nil {
		n.Transcript = []Segment{}
	}
	if n.Decisions == nil {
		n.Decisions = []Decision{}
	}
	if n.Tasks == nil {
		n.Tasks = []Task{}
	}
	if n.Appointments == nil {
		n.Appointments = []Appointment{}
	}
	if n.Figures == nil {
		n.Figures = []Figure{}
	}
	if n.Questions == nil {
		n.Questions = []Question{}
	}
}

// SetTaskDone toggles a to-do.
func (s *Service) SetTaskDone(noteID, taskID string, done bool) (Note, error) {
	return s.update(noteID, func(n *Note) error {
		for i := range n.Tasks {
			if n.Tasks[i].ID == taskID {
				n.Tasks[i].Done = done
				return nil
			}
		}
		return errGone
	})
}

// Regenerate re-runs the analysis of a ready or failed note in language (the stored
// transcript is reused when the tracks were already transcribed).
func (s *Service) Regenerate(id, language string) (Note, error) {
	if !ValidLanguage(language) {
		return Note{}, pipelineError("invalid_language")
	}
	n, err := s.update(id, func(n *Note) error {
		if n.Status != "ready" && n.Status != "failed" {
			return pipelineError("busy")
		}
		n.Language, n.Status, n.Error, n.Attempts, n.NextAt = language, "pending", "", 0, 0
		return nil
	})
	if err == nil {
		s.signal()
	}
	return n, err
}
