// Package recorder joins a room as a hidden, subscribe-only LiveKit participant and
// writes one Ogg/Opus file per received participant track. Files have random names.
package recorder

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
	lksdk "github.com/livekit/server-sdk-go/v2"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media/oggwriter"
)

// Track is one finished participant audio file. Start/End are Unix milliseconds of the
// first and last received packet, used to align speakers on a shared timeline.
// Participant is the LiveKit identity of the speaker. MutedMs is how long the publisher had
// the track muted while it was being recorded (content-free diagnostics).
type Track struct {
	Participant string
	File        string
	Start, End  int64
	MutedMs     int64
}

type LiveKit struct {
	url, key, secret, dir string
	mu                    sync.Mutex
	sessions              map[string]*session
	onTrack               func(room string, t Track)
}

// SetOnTrack registers a callback run once per track when its first packet was written, so
// the track is known durably before the call ends (a restart must not lose it). Call before
// Start.
func (l *LiveKit) SetOnTrack(f func(room string, t Track)) { l.onTrack = f }

type session struct {
	name   string
	room   *lksdk.Room
	mu     sync.Mutex
	closed bool
	tracks []*track
	wg     sync.WaitGroup
}

type track struct {
	Track
	w          *oggwriter.OggWriter
	sid        string    // track publication SID
	mutedSince time.Time // zero while unmuted
}

// NewLiveKit prepares a recorder. dir is created with 0700 permissions.
func NewLiveKit(url, key, secret, dir string) (*LiveKit, error) {
	if url == "" || key == "" || len(secret) < 32 || dir == "" || !filepath.IsAbs(dir) {
		return nil, errors.New("invalid recorder configuration")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return nil, err
	}
	return &LiveKit{url: url, key: key, secret: secret, dir: dir, sessions: map[string]*session{}}, nil
}

// botToken grants hidden, subscribe-only access to a single room. The recorder
// kind makes LiveKit report the room as being recorded to the participants.
func botToken(key, secret, room string) (string, error) {
	yes, no := true, false
	return auth.NewAccessToken(key, secret).
		SetIdentity(RecorderPrefix + token()[:16]).
		SetKind(livekit.ParticipantInfo_EGRESS).
		SetValidFor(time.Minute).
		SetVideoGrant(&auth.VideoGrant{RoomJoin: true, Room: room, Hidden: true, Recorder: true, CanPublish: &no, CanPublishData: &no, CanSubscribe: &yes, CanUpdateOwnMetadata: &no}).
		ToJWT()
}

func (l *LiveKit) Start(ctx context.Context, room string) error {
	l.mu.Lock()
	if _, ok := l.sessions[room]; ok {
		l.mu.Unlock()
		return nil
	}
	s := &session{name: room}
	l.sessions[room] = s
	l.mu.Unlock()
	token, err := botToken(l.key, l.secret, room)
	if err != nil {
		l.drop(room)
		return err
	}
	cb := lksdk.NewRoomCallback()
	cb.OnTrackSubscribed = func(t *webrtc.TrackRemote, pub *lksdk.RemoteTrackPublication, rp *lksdk.RemoteParticipant) {
		account, ok := Recordable(rp.Identity(), rp.Permissions(), pub.Source(), t.Kind() == webrtc.RTPCodecTypeAudio, strings.EqualFold(t.Codec().MimeType, webrtc.MimeTypeOpus))
		if !ok {
			return
		}
		l.record(s, t, account, pub.SID(), pub.IsMuted())
	}
	cb.OnTrackMuted = func(pub lksdk.TrackPublication, _ lksdk.Participant) { s.setMuted(pub.SID(), true) }
	cb.OnTrackUnmuted = func(pub lksdk.TrackPublication, _ lksdk.Participant) { s.setMuted(pub.SID(), false) }
	r := lksdk.NewRoom(cb)
	if err = r.JoinWithContextAndToken(ctx, l.url, token, lksdk.WithAutoSubscribe(true)); err != nil {
		l.drop(room)
		return err
	}
	s.mu.Lock()
	s.room = r
	s.mu.Unlock()
	return nil
}

func (l *LiveKit) drop(room string) {
	l.mu.Lock()
	delete(l.sessions, room)
	l.mu.Unlock()
}

// Identity prefixes: room participants are "p-<random>", the recorder "rec-<random>".
const (
	ParticipantPrefix = "p-"
	RecorderPrefix    = "rec-"
)

// token is a random URL-safe identifier.
func token() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Recordable decides whether a subscribed track is recorded and returns the participant it
// is attributed to. Only room participants ("p-" identities) that are allowed to publish
// and subscribe, and only their Opus microphone audio.
func Recordable(participant string, perms *livekit.ParticipantPermission, source livekit.TrackSource, audio, opus bool) (string, bool) {
	account, ok := participant, strings.HasPrefix(participant, ParticipantPrefix) && len(participant) > len(ParticipantPrefix)
	// perms may be absent from what the server reports about other participants; a
	// publisher always has publish rights then. A reported pending grant is never recorded.
	if !ok || !audio || !opus || (perms != nil && (!perms.CanPublish || !perms.CanSubscribe)) {
		return "", false
	}
	if source != livekit.TrackSource_MICROPHONE && source != livekit.TrackSource_UNKNOWN {
		return "", false
	}
	return account, true
}

// setMuted tracks how long each recorded publication was muted.
func (s *session) setMuted(sid string, muted bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for _, tr := range s.tracks {
		if tr.sid != sid {
			continue
		}
		switch {
		case muted && tr.mutedSince.IsZero():
			tr.mutedSince = now
		case !muted && !tr.mutedSince.IsZero():
			tr.MutedMs += now.Sub(tr.mutedSince).Milliseconds()
			tr.mutedSince = time.Time{}
		}
	}
}

func (l *LiveKit) record(s *session, t *webrtc.TrackRemote, participant, sid string, muted bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	name := token() + ".ogg"
	path := filepath.Join(l.dir, name)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	f.Close()
	// oggwriter truncates the existing 0600 file, preserving its mode.
	w, err := oggwriter.New(path, 48000, 2)
	if err != nil {
		os.Remove(path)
		return
	}
	tr := &track{Track: Track{Participant: participant, File: name}, w: w, sid: sid}
	if muted {
		tr.mutedSince = time.Now()
	}
	s.tracks = append(s.tracks, tr)
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			pkt, _, err := t.ReadRTP()
			if err != nil {
				return
			}
			now := time.Now().UnixMilli()
			s.mu.Lock()
			if s.closed {
				s.mu.Unlock()
				return
			}
			first := tr.Start == 0
			if first {
				tr.Start = now
			}
			tr.End = now
			_ = tr.w.WriteRTP(pkt)
			snapshot := tr.Track
			s.mu.Unlock()
			if first && l.onTrack != nil {
				l.onTrack(s.name, snapshot)
			}
		}
	}()
}

// Stop leaves the room, finalizes files and returns tracks that received audio.
// It is idempotent; an unknown room returns no tracks.
func (l *LiveKit) Stop(_ context.Context, room string) ([]Track, error) {
	l.mu.Lock()
	s := l.sessions[room]
	delete(l.sessions, room)
	l.mu.Unlock()
	if s == nil {
		return nil, nil
	}
	s.mu.Lock()
	s.closed = true
	out := []Track{}
	var failed error
	for _, tr := range s.tracks {
		if !tr.mutedSince.IsZero() {
			tr.MutedMs += time.Since(tr.mutedSince).Milliseconds()
		}
		err := tr.w.Close()
		if tr.Start == 0 {
			os.Remove(filepath.Join(l.dir, tr.File))
			continue
		}
		if err != nil {
			failed = err
		}
		out = append(out, tr.Track)
	}
	r := s.room
	s.mu.Unlock()
	if r != nil {
		r.Disconnect()
	}
	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
	return out, failed
}
