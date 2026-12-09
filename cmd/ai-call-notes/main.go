// Command ai-call-notes serves the notes API, the demo page and the processing worker.
// Configuration is read from environment variables (see .env.example).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // NOTES_TIMEZONE works without system zone files

	aicallnotes "github.com/Jclaw-AI/ai-call-notes"
	"github.com/Jclaw-AI/ai-call-notes/internal/notes"
	"github.com/Jclaw-AI/ai-call-notes/internal/recorder"
	"github.com/Jclaw-AI/ai-call-notes/internal/rooms"
	"github.com/Jclaw-AI/ai-call-notes/internal/server"
)

// Defaults. The LLM defaults to APIRouter; transcription has no default endpoint.
const (
	defaultLLMBaseURL = "https://apirouter.jp/v1"
	defaultLLMModel   = "claude-haiku-5-5"
	defaultASRModel   = "whisper-1"
	apirouterSignup   = "https://apirouter.jp/register?aff=jclawai-ai-call-notes&utm_source=github&utm_medium=app&utm_campaign=ai-call-notes"
)

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// healthcheck exits 0 when the local server answers /healthz (for container health checks).
func healthcheck() {
	addr := env("LISTEN_ADDR", ":8080")
	if strings.HasPrefix(addr, ":") {
		addr = "127.0.0.1" + addr
	}
	c := &http.Client{Timeout: 3 * time.Second}
	res, err := c.Get("http://" + addr + "/healthz")
	if err != nil || res.StatusCode != http.StatusOK {
		os.Exit(1)
	}
	os.Exit(0)
}

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		healthcheck()
	}
	dataDir, err := filepath.Abs(env("DATA_DIR", "data"))
	if err != nil {
		log.Fatal("invalid DATA_DIR")
	}
	zone, err := time.LoadLocation(env("NOTES_TIMEZONE", "Asia/Tokyo"))
	if err != nil {
		log.Fatal("invalid NOTES_TIMEZONE")
	}
	language := env("NOTES_LANGUAGE", "ja")
	if !notes.ValidLanguage(language) {
		log.Fatal("NOTES_LANGUAGE must be one of ja, en, zh, zh-Hant")
	}
	ffmpeg, err := notes.NewFFmpeg(env("FFMPEG_PATH", ""))
	if err != nil {
		log.Fatal("ffmpeg not found: install ffmpeg or set FFMPEG_PATH")
	}
	allowHTTP := env("PROVIDER_ALLOW_HTTP", "") == "1"
	cfg := notes.Config{
		Transcription: notes.ProviderConfig{
			BaseURL:   env("TRANSCRIBE_BASE_URL", ""),
			Model:     env("TRANSCRIBE_MODEL", defaultASRModel),
			APIKey:    env("TRANSCRIBE_API_KEY", ""),
			AllowHTTP: allowHTTP,
		},
		LLM: notes.ProviderConfig{
			BaseURL:   env("LLM_BASE_URL", defaultLLMBaseURL),
			Model:     env("LLM_MODEL", defaultLLMModel),
			APIKey:    env("LLM_API_KEY", ""),
			AllowHTTP: allowHTTP,
		},
		TranscriptionLanguage: env("TRANSCRIBE_LANGUAGE", ""),
		Language:              language,
		Zone:                  zone,
		FFmpeg:                ffmpeg,
	}
	svc, err := notes.New(dataDir, cfg)
	if err != nil {
		log.Fatal("cannot open DATA_DIR")
	}
	if !cfg.Transcription.Configured() {
		log.Print("transcription is not configured: set TRANSCRIBE_BASE_URL and TRANSCRIBE_API_KEY")
	}
	if !cfg.LLM.Configured() {
		log.Print("LLM is not configured: set LLM_API_KEY (APIRouter: " + apirouterSignup + ")")
	}

	var mgr *rooms.Manager
	if url := env("LIVEKIT_URL", ""); url != "" {
		key, secret := env("LIVEKIT_API_KEY", ""), env("LIVEKIT_API_SECRET", "")
		rec, err := recorder.NewLiveKit(url, key, secret, svc.AudioDir())
		if err != nil {
			log.Fatal("invalid LiveKit configuration: LIVEKIT_API_KEY and a LIVEKIT_API_SECRET of at least 32 characters are required")
		}
		mgr = rooms.New(env("LIVEKIT_PUBLIC_URL", url), key, secret, rec, svc)
		log.Print("rooms enabled (LiveKit)")
	}

	static, err := aicallnotes.Static()
	if err != nil {
		log.Fatal(err)
	}
	srv := &server.Server{Notes: svc, Rooms: mgr, AccessToken: env("ACCESS_TOKEN", ""), Static: static,
		TmpDir: filepath.Join(dataDir, "tmp"), APIRouterURL: apirouterSignup}
	if srv.AccessToken == "" {
		log.Print("ACCESS_TOKEN is not set: the API is open to anyone who can reach it")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go svc.Run(ctx)

	addr := env("LISTEN_ADDR", ":8080")
	hs := &http.Server{Addr: addr, Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = hs.Shutdown(shutdown)
	}()
	log.Printf("listening on %s", addr)
	if err := hs.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
