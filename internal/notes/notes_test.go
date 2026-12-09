package notes

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Jclaw-AI/ai-call-notes/internal/fakeai"
)

func tone(t *testing.T, dir string) string {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	out := filepath.Join(dir, "tone.wav")
	cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=20", "-ar", "16000", out)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v %s", err, b)
	}
	return out
}

func newService(t *testing.T, base string) *Service {
	t.Helper()
	ff, err := NewFFmpeg("")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	cfg := Config{
		Transcription: ProviderConfig{BaseURL: base, Model: "fake-whisper", APIKey: "test"},
		LLM:           ProviderConfig{BaseURL: base, Model: "fake-llm", APIKey: "test"},
		Language:      "ja",
		FFmpeg:        ff,
	}
	s, err := New(t.TempDir(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestUploadToNoteAndAsk(t *testing.T) {
	api := httptest.NewServer(fakeai.Handler())
	defer api.Close()
	s := newService(t, api.URL+"/v1")
	src := tone(t, t.TempDir())
	ctx := context.Background()

	n, err := s.AddUpload(ctx, src, "meeting.wav", "ja", time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if n.Status != "pending" || n.Seconds < 19 {
		t.Fatalf("queued note = %+v", n)
	}
	if !s.step(ctx) {
		t.Fatal("no note processed")
	}
	n, err = s.Get(n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n.Status != "ready" || n.Error != "" {
		t.Fatalf("status %q error %q", n.Status, n.Error)
	}
	if len(n.Transcript) != 5 || n.Transcript[0].Speaker != speakerUnknown {
		t.Fatalf("transcript = %+v", n.Transcript)
	}
	if len(n.Decisions) != 1 || len(n.Tasks) != 1 || len(n.Appointments) != 1 || len(n.Figures) != 1 || len(n.Questions) != 1 {
		t.Fatalf("analysis = %+v", n)
	}
	if ev := n.Decisions[0].Evidence; ev == nil || *ev != n.Transcript[1].Start {
		t.Fatalf("decision evidence = %v", ev)
	}
	if n.TranslationState != translationNone {
		t.Fatalf("translation state = %q", n.TranslationState)
	}
	if _, err := s.AudioFile(n.ID); err != nil {
		t.Fatalf("audio: %v", err)
	}

	if _, err := s.SetTaskDone(n.ID, n.Tasks[0].ID, true); err != nil {
		t.Fatal(err)
	}

	a, err := s.Ask(ctx, "ブースの見積もりはいくら？", "ja")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.Answer, "[1]") || len(a.Sources) == 0 || a.Sources[0].NoteID != n.ID {
		t.Fatalf("answer = %+v", a)
	}
	if _, err := s.Ask(ctx, "zzzz qqqq", "ja"); !errors.Is(err, ErrNoSources) {
		t.Fatalf("unrelated question: %v", err)
	}

	if err := s.Delete(n.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(n.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
}

func TestNotConfigured(t *testing.T) {
	s := newService(t, "")
	src := tone(t, t.TempDir())
	ctx := context.Background()
	n, err := s.AddUpload(ctx, src, "a.wav", "", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	s.step(ctx)
	n, _ = s.Get(n.ID)
	if n.Status != "failed" || n.Error != codeNotConfigured {
		t.Fatalf("status %q error %q", n.Status, n.Error)
	}
}

func TestInvalidUpload(t *testing.T) {
	s := newService(t, "http://127.0.0.1:1/v1")
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	bad := filepath.Join(t.TempDir(), "x.m4a")
	if err := writeFile(bad, "not audio"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddUpload(context.Background(), bad, "x", "ja", time.Time{}); err == nil || err.Error() != "invalid_audio" {
		t.Fatalf("err = %v", err)
	}
}

func TestEndpoint(t *testing.T) {
	for base, ok := range map[string]bool{
		"https://apirouter.jp/v1":   true,
		"http://127.0.0.1:9090/v1":  true,
		"http://localhost:9090/v1":  true,
		"http://example.com/v1":     false,
		"https://u:p@example.com/":  false,
		"":                          false,
		"https://example.com/v1?x=": false,
	} {
		if _, err := endpoint(base, "/chat/completions", false); (err == nil) != ok {
			t.Errorf("%q: err = %v", base, err)
		}
	}
	if _, err := endpoint("http://fakeai:9090/v1", "/x", true); err != nil {
		t.Errorf("allowHTTP: %v", err)
	}
}

func TestParseAnalysis(t *testing.T) {
	start := time.Date(2026, 12, 9, 10, 0, 0, 0, time.FixedZone("JST", 9*3600))
	good := `{"title":"t","summary":"s","tasks":[{"text":"x","owner":"me","due_text":"金曜","due_date":"2026-12-11","evidence_ms":1000}],
"appointments":[{"what":"m","when_text":"火曜 15 時","starts_at":"2026-12-15T15:00:00+09:00"}]}`
	a, err := parseAnalysis(good, 5000, start)
	if err != nil {
		t.Fatal(err)
	}
	if a.Tasks[0].Owner != "me" || a.Tasks[0].DueDate != "2026-12-11" || a.Appointments[0].StartsAt == "" {
		t.Fatalf("analysis = %+v", a)
	}
	for name, bad := range map[string]string{
		"no summary":        `{"title":"t"}`,
		"unknown field":     `{"summary":"s","extra":1}`,
		"evidence too late": `{"summary":"s","decisions":[{"text":"d","evidence_ms":9000}]}`,
		"bad owner":         `{"summary":"s","tasks":[{"text":"x","owner":"boss"}]}`,
		"date without text": `{"summary":"s","tasks":[{"text":"x","due_date":"2026-12-11"}]}`,
		"far date":          `{"summary":"s","appointments":[{"what":"m","when_text":"w","starts_at":"2040-01-01T00:00:00Z"}]}`,
		"empty text":        `{"summary":"s","decisions":[{"text":" "}]}`,
		"trailing data":     `{"summary":"s"} {}`,
		"title too long":    `{"summary":"s","title":"` + strings.Repeat("あ", 31) + `"}`,
	} {
		if _, err := parseAnalysis(bad, 5000, start); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func writeFile(path, s string) error { return os.WriteFile(path, []byte(s), 0600) }
