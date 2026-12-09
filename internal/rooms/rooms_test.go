package rooms

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/Jclaw-AI/ai-call-notes/internal/notes"
	"github.com/Jclaw-AI/ai-call-notes/internal/recorder"
)

type fakeRecorder struct {
	mu             sync.Mutex
	started, stops int
	fail           bool
}

func (f *fakeRecorder) Start(ctx context.Context, room string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return errors.New("down")
	}
	f.started++
	return nil
}

func (f *fakeRecorder) Stop(ctx context.Context, room string) ([]recorder.Track, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stops++
	return []recorder.Track{{Participant: "p-a", File: "a.ogg", Start: 1, End: 2}}, nil
}

type fakeSink struct{ people []notes.Participant }

func (f *fakeSink) AddRoom(ctx context.Context, room string, people []notes.Participant, tracks []notes.RoomTrack, language string) ([]notes.Note, error) {
	f.people = people
	out := []notes.Note{}
	for _, p := range people {
		out = append(out, notes.Note{ID: "note-" + p.ID, Owner: p.ID})
	}
	return out, nil
}

const secret = "0123456789abcdef0123456789abcdef" // gitleaks:allow (test-only value)

func setup(t *testing.T) (*Manager, *fakeRecorder, *fakeSink, string, string, string) {
	t.Helper()
	rec, sink := &fakeRecorder{}, &fakeSink{}
	m := New("ws://localhost:7880", "devkey", secret, rec, sink)
	v, err := m.Create("打ち合わせ", "ja")
	if err != nil {
		t.Fatal(err)
	}
	a, tok, url, _, err := m.Join(v.ID, "Aさん")
	if err != nil || tok == "" || url == "" || !strings.HasPrefix(a, recorder.ParticipantPrefix) {
		t.Fatalf("join a: %v", err)
	}
	b, _, _, _, err := m.Join(v.ID, "Bさん")
	if err != nil {
		t.Fatal(err)
	}
	return m, rec, sink, v.ID, a, b
}

func TestRecordingNeedsBothConsents(t *testing.T) {
	m, rec, sink, id, a, b := setup(t)
	ctx := context.Background()
	if _, _, _, _, err := m.Join(id, "C"); !errors.Is(err, ErrFull) {
		t.Fatalf("third join: %v", err)
	}
	v, _ := m.Consent(ctx, id, a, true)
	if v.State != StateNone || rec.started != 0 {
		t.Fatal("recording started with one consent")
	}
	v, _ = m.Consent(ctx, id, b, true)
	if v.State != StateActive || rec.started != 1 {
		t.Fatalf("state %q after both consents", v.State)
	}
	// Withdrawal stops the recording for good and creates one note per participant.
	v, _ = m.Consent(ctx, id, b, false)
	if v.State != StateStopped || rec.stops != 1 || len(sink.people) != 2 {
		t.Fatalf("state %q stops %d", v.State, rec.stops)
	}
	if v.NoteID != "note-"+b {
		t.Fatalf("note id = %q", v.NoteID)
	}
	if v, _ = m.Consent(ctx, id, b, true); v.State != StateStopped || rec.started != 1 {
		t.Fatal("recording restarted after stop")
	}
	if _, _, _, _, err := m.Join(id, "D"); !errors.Is(err, ErrClosed) {
		t.Fatalf("join after stop: %v", err)
	}
}

func TestLeaveStopsRecording(t *testing.T) {
	m, rec, _, id, a, b := setup(t)
	ctx := context.Background()
	m.Consent(ctx, id, a, true)
	m.Consent(ctx, id, b, true)
	if err := m.Leave(id, a); err != nil {
		t.Fatal(err)
	}
	v, _ := m.Get(id, b)
	if v.State != StateStopped || rec.stops != 1 {
		t.Fatalf("state %q", v.State)
	}
	if _, err := m.Consent(ctx, id, a, true); !errors.Is(err, ErrClosed) {
		t.Fatalf("consent after leaving: %v", err)
	}
}

func TestRecorderFailureResetsConsent(t *testing.T) {
	m, rec, _, id, a, b := setup(t)
	rec.fail = true
	ctx := context.Background()
	m.Consent(ctx, id, a, true)
	v, _ := m.Consent(ctx, id, b, true)
	if v.State != StateNone || v.Error != "recorder_unavailable" {
		t.Fatalf("state %q error %q", v.State, v.Error)
	}
	for _, p := range v.People {
		if p.Consent {
			t.Fatal("consent kept after recorder failure")
		}
	}
}

func TestUnknownParticipant(t *testing.T) {
	m, _, _, id, _, _ := setup(t)
	if _, err := m.Get(id, "p-unknown"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get: %v", err)
	}
	if _, err := m.Consent(context.Background(), id, "p-unknown", true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("consent: %v", err)
	}
	if _, err := m.Create("x", "xx"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("bad language: %v", err)
	}
}
