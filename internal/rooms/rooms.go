// Package rooms runs two-party LiveKit rooms with consent-gated recording.
//
// Consent model: recording starts only after every participant in the room (exactly two)
// has agreed. Any participant can withdraw at any time, which stops the recording for
// good; leaving the room does the same. Each consenting participant then gets their own
// note (see notes.AddRoom). Rooms live in memory: a restart ends them.
package rooms

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/Jclaw-AI/ai-call-notes/internal/notes"
	"github.com/Jclaw-AI/ai-call-notes/internal/recorder"
	"github.com/livekit/protocol/auth"
)

// Recording states.
const (
	StateNone    = "none"    // waiting for both participants to agree
	StateActive  = "active"  // recording
	StateStopped = "stopped" // finished; notes are being generated
)

// Capacity is the number of participants per room.
const Capacity = 2

var (
	ErrNotFound = errors.New("not_found")
	ErrFull     = errors.New("room_full")
	ErrClosed   = errors.New("room_closed")
	ErrInvalid  = errors.New("invalid_request")
)

// Recorder is the subset of recorder.LiveKit used here.
type Recorder interface {
	Start(ctx context.Context, room string) error
	Stop(ctx context.Context, room string) ([]recorder.Track, error)
}

// NoteSink receives finished recordings.
type NoteSink interface {
	AddRoom(ctx context.Context, room string, people []notes.Participant, tracks []notes.RoomTrack, language string) ([]notes.Note, error)
}

type participant struct {
	ID, Name string
	Consent  bool
	Left     bool
}

type room struct {
	ID       string
	Title    string
	Language string
	Created  time.Time
	State    string
	People   []*participant
	Notes    map[string]string // participant id -> note id
	Error    string
}

// Manager holds the rooms.
type Manager struct {
	publicURL, key, secret string
	rec                    Recorder
	sink                   NoteSink
	mu                     sync.Mutex
	rooms                  map[string]*room
	now                    func() time.Time
}

// New creates a manager. publicURL is the LiveKit URL browsers connect to.
func New(publicURL, key, secret string, rec Recorder, sink NoteSink) *Manager {
	return &Manager{publicURL: publicURL, key: key, secret: secret, rec: rec, sink: sink, rooms: map[string]*room{}, now: time.Now}
}

func token(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func cleanName(raw string, max int) (string, bool) {
	name := strings.TrimSpace(raw)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > max || strings.ContainsAny(name, "\x00\r\n") {
		return "", false
	}
	return name, true
}

// View is a room as one participant sees it.
type View struct {
	ID       string       `json:"id"`
	Title    string       `json:"title"`
	Language string       `json:"language"`
	State    string       `json:"state"`
	People   []PersonView `json:"participants"`
	NoteID   string       `json:"note_id,omitempty"`
	Error    string       `json:"error,omitempty"`
}

type PersonView struct {
	Name    string `json:"name"`
	Me      bool   `json:"me"`
	Consent bool   `json:"consent"`
	Left    bool   `json:"left"`
}

func (r *room) view(pid string) View {
	v := View{ID: r.ID, Title: r.Title, Language: r.Language, State: r.State, People: []PersonView{}, NoteID: r.Notes[pid], Error: r.Error}
	for _, p := range r.People {
		v.People = append(v.People, PersonView{Name: p.Name, Me: p.ID == pid, Consent: p.Consent, Left: p.Left})
	}
	return v
}

// Create opens a room.
func (m *Manager) Create(title, language string) (View, error) {
	title, ok := cleanName(title, 80)
	if !ok {
		title = "Room"
	}
	if !notes.ValidLanguage(language) {
		return View{}, ErrInvalid
	}
	r := &room{ID: token(12), Title: title, Language: language, Created: m.now(), State: StateNone, Notes: map[string]string{}}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.expireLocked()
	m.rooms[r.ID] = r
	return r.view(""), nil
}

// Join adds a participant and returns their secret participant id and LiveKit token.
func (m *Manager) Join(roomID, name string) (pid, lkToken, url string, v View, err error) {
	name, ok := cleanName(name, 40)
	if !ok {
		return "", "", "", View{}, ErrInvalid
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.rooms[roomID]
	if r == nil {
		return "", "", "", View{}, ErrNotFound
	}
	if r.State != StateNone {
		return "", "", "", View{}, ErrClosed
	}
	if len(r.People) >= Capacity {
		return "", "", "", View{}, ErrFull
	}
	p := &participant{ID: recorder.ParticipantPrefix + token(12), Name: name}
	yes := true
	lkToken, err = auth.NewAccessToken(m.key, m.secret).SetIdentity(p.ID).SetName(name).SetValidFor(3 * time.Hour).
		SetVideoGrant(&auth.VideoGrant{RoomJoin: true, Room: r.ID, CanPublish: &yes, CanSubscribe: &yes}).ToJWT()
	if err != nil {
		return "", "", "", View{}, err
	}
	r.People = append(r.People, p)
	return p.ID, lkToken, m.publicURL, r.view(p.ID), nil
}

func (r *room) person(pid string) *participant {
	for _, p := range r.People {
		if p.ID == pid {
			return p
		}
	}
	return nil
}

// Get returns the room as participant pid sees it.
func (m *Manager) Get(roomID, pid string) (View, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.rooms[roomID]
	if r == nil || r.person(pid) == nil {
		return View{}, ErrNotFound
	}
	return r.view(pid), nil
}

// Consent records a participant's agreement (yes) or withdrawal (no). Recording starts
// once both present participants agreed; a withdrawal while recording stops it.
func (m *Manager) Consent(ctx context.Context, roomID, pid string, yes bool) (View, error) {
	m.mu.Lock()
	r := m.rooms[roomID]
	if r == nil || r.person(pid) == nil {
		m.mu.Unlock()
		return View{}, ErrNotFound
	}
	p := r.person(pid)
	if p.Left {
		m.mu.Unlock()
		return View{}, ErrClosed
	}
	p.Consent = yes
	start, stop := false, false
	switch r.State {
	case StateNone:
		start = yes && len(r.People) == Capacity && allConsented(r)
		if start {
			r.State = StateActive
		}
	case StateActive:
		stop = !yes
	}
	m.mu.Unlock()
	if start {
		if err := m.rec.Start(ctx, r.ID); err != nil {
			log.Print("rooms: recorder failed to join")
			m.mu.Lock()
			r.State, r.Error = StateNone, "recorder_unavailable"
			for _, q := range r.People {
				q.Consent = false
			}
			m.mu.Unlock()
		}
	}
	if stop {
		m.finish(r)
	}
	return m.Get(roomID, pid)
}

func allConsented(r *room) bool {
	for _, p := range r.People {
		if !p.Consent || p.Left {
			return false
		}
	}
	return true
}

// Leave marks a participant as gone; leaving during a recording stops it.
func (m *Manager) Leave(roomID, pid string) error {
	m.mu.Lock()
	r := m.rooms[roomID]
	if r == nil || r.person(pid) == nil {
		m.mu.Unlock()
		return ErrNotFound
	}
	r.person(pid).Left = true
	stop := r.State == StateActive
	m.mu.Unlock()
	if stop {
		m.finish(r)
	}
	return nil
}

// finish stops the recorder and hands the tracks to the note sink, once.
func (m *Manager) finish(r *room) {
	m.mu.Lock()
	if r.State != StateActive {
		m.mu.Unlock()
		return
	}
	r.State = StateStopped
	people := []notes.Participant{}
	for _, p := range r.People {
		people = append(people, notes.Participant{ID: p.ID, Name: p.Name})
	}
	m.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	tracks, err := m.rec.Stop(ctx, r.ID)
	if err != nil {
		log.Print("rooms: recorder stop reported an error")
	}
	out := []notes.RoomTrack{}
	for _, t := range tracks {
		out = append(out, notes.RoomTrack{Participant: t.Participant, File: t.File, Start: t.Start, End: t.End, MutedMs: t.MutedMs})
	}
	created, err := m.sink.AddRoom(ctx, r.ID, people, out, r.Language)
	m.mu.Lock()
	defer m.mu.Unlock()
	if err != nil {
		r.Error = "no_audio"
		return
	}
	for _, n := range created {
		r.Notes[n.Owner] = n.ID
	}
}

// expireLocked forgets rooms older than a day that are not recording.
func (m *Manager) expireLocked() {
	cutoff := m.now().Add(-24 * time.Hour)
	for id, r := range m.rooms {
		if r.Created.Before(cutoff) && r.State != StateActive {
			delete(m.rooms, id)
		}
	}
}
