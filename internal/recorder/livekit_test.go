package recorder

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/livekit"
)

func TestBotTokenIsHiddenSubscribeOnly(t *testing.T) {
	secret := "synthetic-secret-synthetic-secret-0123" // gitleaks:allow (test-only value)
	raw, err := botToken("synthetic", secret, "room-1")
	if err != nil {
		t.Fatal(err)
	}
	v, err := auth.ParseAPIToken(raw)
	if err != nil {
		t.Fatal(err)
	}
	_, grants, err := v.Verify(secret)
	if err != nil {
		t.Fatal(err)
	}
	g := grants.Video
	if !g.RoomJoin || g.Room != "room-1" || !g.Hidden || !g.Recorder || g.GetCanPublish() || g.GetCanPublishData() || !g.GetCanSubscribe() || grants.GetParticipantKind() != livekit.ParticipantInfo_EGRESS {
		t.Fatalf("unexpected grant %+v", g)
	}
}

func TestDirectoryPermissionsAndIdempotentStop(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "rec")
	l, err := NewLiveKit("http://127.0.0.1:7880", "synthetic", "synthetic-secret-synthetic-secret-0123", dir)
	if err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(dir)
	if info.Mode().Perm() != 0700 {
		t.Fatal(info.Mode())
	}
	if tracks, err := l.Stop(context.Background(), "missing"); err != nil || len(tracks) != 0 {
		t.Fatal(tracks, err)
	}
	if _, err := NewLiveKit("http://127.0.0.1:7880", "synthetic", "short", dir); err == nil {
		t.Fatal("weak secret accepted")
	}
}

// Only room participants' Opus microphone tracks are recorded.
func TestRecordableAdmittedAccountsOnly(t *testing.T) {
	acct := "p-" + strings.Repeat("A", 16)
	admitted := &livekit.ParticipantPermission{CanPublish: true, CanSubscribe: true}
	pending := &livekit.ParticipantPermission{}
	mic := livekit.TrackSource_MICROPHONE
	for _, tc := range []struct {
		name     string
		identity string
		perms    *livekit.ParticipantPermission
		source   livekit.TrackSource
		audio    bool
		opus     bool
		want     string
	}{
		{"participant", acct, admitted, mic, true, true, acct},
		{"permissions not reported", acct, nil, livekit.TrackSource_UNKNOWN, true, true, acct},
		{"no publish permission", acct, pending, mic, true, true, ""},
		{"publish without subscribe", acct, &livekit.ParticipantPermission{CanPublish: true}, mic, true, true, ""},
		{"recorder bot", "rec-0123456789abcdef", admitted, mic, true, true, ""},
		{"unknown identity", "someone", admitted, mic, true, true, ""},
		{"screen share audio", acct, admitted, livekit.TrackSource_SCREEN_SHARE_AUDIO, true, true, ""},
		{"video", acct, admitted, livekit.TrackSource_CAMERA, false, false, ""},
		{"non-opus", acct, admitted, mic, true, false, ""},
	} {
		got, ok := Recordable(tc.identity, tc.perms, tc.source, tc.audio, tc.opus)
		if got != tc.want || ok != (tc.want != "") {
			t.Errorf("%s: %q %v", tc.name, got, ok)
		}
	}
}
