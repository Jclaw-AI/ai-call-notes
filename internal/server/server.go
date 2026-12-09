// Package server is the HTTP API and the demo web page.
package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Jclaw-AI/ai-call-notes/internal/notes"
	"github.com/Jclaw-AI/ai-call-notes/internal/rooms"
)

const (
	maxUpload  = 200 << 20
	cookieName = "acn_session"
)

// Server wires the notes service, optional rooms and the static page.
type Server struct {
	Notes       *notes.Service
	Rooms       *rooms.Manager // nil when LiveKit is not configured
	AccessToken string         // "" = no authentication (local use only)
	Static      fs.FS
	TmpDir      string
	// APIRouterURL is the sign-up link shown when no LLM key is configured.
	APIRouterURL string
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(s.Static))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { reply(w, 200, map[string]any{"ok": true}) })
	mux.HandleFunc("POST /api/session", s.session)
	mux.HandleFunc("GET /api/config", s.auth(s.config))
	mux.HandleFunc("GET /api/notes", s.auth(s.list))
	mux.HandleFunc("POST /api/notes", s.auth(s.upload))
	mux.HandleFunc("GET /api/notes/{id}", s.auth(s.get))
	mux.HandleFunc("DELETE /api/notes/{id}", s.auth(s.delete))
	mux.HandleFunc("GET /api/notes/{id}/audio", s.auth(s.audio))
	mux.HandleFunc("POST /api/notes/{id}/regenerate", s.auth(s.regenerate))
	mux.HandleFunc("POST /api/notes/{id}/tasks/{task}", s.auth(s.task))
	mux.HandleFunc("POST /api/ask", s.auth(s.ask))
	mux.HandleFunc("POST /api/rooms", s.auth(s.roomCreate))
	mux.HandleFunc("POST /api/rooms/{id}/join", s.auth(s.roomJoin))
	mux.HandleFunc("GET /api/rooms/{id}", s.auth(s.roomGet))
	mux.HandleFunc("POST /api/rooms/{id}/consent", s.auth(s.roomConsent))
	mux.HandleFunc("POST /api/rooms/{id}/leave", s.auth(s.roomLeave))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
			// Cookie-authenticated writes must come from this page.
			if r.Method != http.MethodGet && r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				errorReply(w, 403, "cross_site")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func errorReply(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]string{"error": code})
}

// errorFor maps service errors to HTTP replies. Provider details never reach clients.
func errorFor(w http.ResponseWriter, err error) {
	code := err.Error()
	switch {
	case errors.Is(err, notes.ErrNotFound), errors.Is(err, rooms.ErrNotFound):
		errorReply(w, 404, "not_found")
	case errors.Is(err, rooms.ErrFull), errors.Is(err, rooms.ErrClosed):
		errorReply(w, 409, code)
	case errors.Is(err, rooms.ErrInvalid):
		errorReply(w, 400, code)
	case code == "not_configured":
		errorReply(w, 503, code)
	case code == "no_sources":
		errorReply(w, 200, code)
	case code == "invalid_language", code == "invalid_audio", code == "invalid_question":
		errorReply(w, 400, code)
	case code == "busy":
		errorReply(w, 409, code)
	case code == "provider_error", code == "invalid_output", code == "ffmpeg_missing":
		errorReply(w, 502, code)
	default:
		log.Print("server: internal error")
		errorReply(w, 500, "internal_error")
	}
}

func (s *Server) authorized(r *http.Request) bool {
	if s.AccessToken == "" {
		return true
	}
	given := ""
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		given = strings.TrimPrefix(h, "Bearer ")
	} else if c, err := r.Cookie(cookieName); err == nil {
		given = c.Value
	}
	return subtle.ConstantTimeCompare([]byte(given), []byte(s.AccessToken)) == 1
}

func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(r) {
			errorReply(w, 401, "unauthorized")
			return
		}
		next(w, r)
	}
}

// session exchanges the access token for an HttpOnly cookie (so <audio> can load files).
func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in) != nil {
		errorReply(w, 400, "invalid_request")
		return
	}
	if s.AccessToken == "" || subtle.ConstantTimeCompare([]byte(in.Token), []byte(s.AccessToken)) != 1 {
		time.Sleep(500 * time.Millisecond)
		errorReply(w, 401, "unauthorized")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: s.AccessToken, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", MaxAge: 30 * 24 * 3600})
	reply(w, 200, map[string]bool{"ok": true})
}

func (s *Server) config(w http.ResponseWriter, _ *http.Request) {
	asr, llm := s.Notes.Providers()
	reply(w, 200, map[string]any{
		"language":               s.Notes.Language(),
		"languages":              notes.Languages(),
		"transcription_ready":    asr,
		"llm_ready":              llm,
		"rooms":                  s.Rooms != nil,
		"apirouter_signup":       s.APIRouterURL,
		"max_upload_megabytes":   maxUpload >> 20,
		"authentication_enabled": s.AccessToken != "",
	})
}

// summary is the list view of a note (no transcript).
func summary(n notes.Note) map[string]any {
	open := 0
	for _, t := range n.Tasks {
		if !t.Done {
			open++
		}
	}
	return map[string]any{"id": n.ID, "kind": n.Kind, "label": n.Label, "name": n.Name, "peer_name": n.PeerName, "created_at": n.Created,
		"duration_s": n.Seconds, "status": n.Status, "error": n.Error, "language": n.Language, "title": n.Title, "headline": n.Headline,
		"open_tasks": open, "appointments": len(n.Appointments), "decisions": len(n.Decisions)}
}

func (s *Server) list(w http.ResponseWriter, _ *http.Request) {
	all, err := s.Notes.List()
	if err != nil {
		errorFor(w, err)
		return
	}
	out := []map[string]any{}
	for _, n := range all {
		out = append(out, summary(n))
	}
	reply(w, 200, map[string]any{"notes": out})
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	n, err := s.Notes.Get(r.PathValue("id"))
	if err != nil {
		errorFor(w, err)
		return
	}
	reply(w, 200, n)
}

func (s *Server) delete(w http.ResponseWriter, r *http.Request) {
	if err := s.Notes.Delete(r.PathValue("id")); err != nil {
		errorFor(w, err)
		return
	}
	w.WriteHeader(204)
}

func (s *Server) audio(w http.ResponseWriter, r *http.Request) {
	path, err := s.Notes.AudioFile(r.PathValue("id"))
	if err != nil {
		errorFor(w, err)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		errorReply(w, 404, "not_found")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		errorReply(w, 404, "not_found")
		return
	}
	w.Header().Set("Content-Type", "audio/ogg")
	http.ServeContent(w, r, "audio.ogg", info.ModTime(), f)
}

// upload accepts multipart fields audio (file), language, label and started_at (Unix s).
func (s *Server) upload(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(10 * time.Minute))
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+64<<10)
	mr, err := r.MultipartReader()
	if err != nil {
		errorReply(w, 400, "invalid_request")
		return
	}
	language, label, started := "", "", time.Time{}
	tmp := ""
	defer func() {
		if tmp != "" {
			os.Remove(tmp)
		}
	}()
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			errorReply(w, 400, "invalid_request")
			return
		}
		switch part.FormName() {
		case "language":
			v, _ := io.ReadAll(io.LimitReader(part, 16))
			language = strings.TrimSpace(string(v))
		case "label":
			v, _ := io.ReadAll(io.LimitReader(part, 400))
			label = strings.TrimSpace(string(v))
		case "started_at":
			v, _ := io.ReadAll(io.LimitReader(part, 20))
			if sec, e := strconv.ParseInt(strings.TrimSpace(string(v)), 10, 64); e == nil && sec > 0 {
				started = time.Unix(sec, 0)
			}
		case "audio":
			if tmp != "" {
				errorReply(w, 400, "invalid_request")
				return
			}
			f, err := os.CreateTemp(s.TmpDir, "upload-*")
			if err != nil {
				errorReply(w, 503, "service_unavailable")
				return
			}
			tmp = f.Name()
			n, err := io.Copy(f, io.LimitReader(part, maxUpload+1))
			f.Close()
			if err != nil || n == 0 || n > maxUpload {
				errorReply(w, 400, "invalid_audio")
				return
			}
			if label == "" {
				label = filepath.Base(part.FileName())
			}
		}
	}
	if tmp == "" {
		errorReply(w, 400, "invalid_audio")
		return
	}
	if len([]rune(label)) > 120 {
		label = string([]rune(label)[:120])
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	n, err := s.Notes.AddUpload(ctx, tmp, label, language, started)
	tmp = "" // AddUpload removed it
	if err != nil {
		errorFor(w, err)
		return
	}
	reply(w, 202, summary(n))
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		errorReply(w, 400, "invalid_request")
		return false
	}
	return true
}

func (s *Server) regenerate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Language string `json:"language"`
	}
	if !decode(w, r, &in) {
		return
	}
	n, err := s.Notes.Regenerate(r.PathValue("id"), in.Language)
	if err != nil {
		errorFor(w, err)
		return
	}
	reply(w, 202, summary(n))
}

func (s *Server) task(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Done bool `json:"done"`
	}
	if !decode(w, r, &in) {
		return
	}
	n, err := s.Notes.SetTaskDone(r.PathValue("id"), r.PathValue("task"), in.Done)
	if err != nil {
		errorFor(w, err)
		return
	}
	reply(w, 200, n)
}

func (s *Server) ask(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Question string `json:"question"`
		Language string `json:"language"`
	}
	if !decode(w, r, &in) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	a, err := s.Notes.Ask(ctx, in.Question, in.Language)
	if errors.Is(err, notes.ErrNoSources) {
		reply(w, 200, map[string]any{"answer": "", "sources": []any{}, "error": "no_sources"})
		return
	}
	if err != nil {
		errorFor(w, err)
		return
	}
	reply(w, 200, a)
}

// ---- rooms ----

func (s *Server) roomsReady(w http.ResponseWriter) bool {
	if s.Rooms == nil {
		errorReply(w, 503, "rooms_disabled")
		return false
	}
	return true
}

func participantID(r *http.Request) string { return r.Header.Get("X-Participant") }

func (s *Server) roomCreate(w http.ResponseWriter, r *http.Request) {
	if !s.roomsReady(w) {
		return
	}
	var in struct {
		Title    string `json:"title"`
		Language string `json:"language"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Language == "" {
		in.Language = s.Notes.Language()
	}
	v, err := s.Rooms.Create(in.Title, in.Language)
	if err != nil {
		errorFor(w, err)
		return
	}
	reply(w, 201, v)
}

func (s *Server) roomJoin(w http.ResponseWriter, r *http.Request) {
	if !s.roomsReady(w) {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	pid, tok, url, v, err := s.Rooms.Join(r.PathValue("id"), in.Name)
	if err != nil {
		errorFor(w, err)
		return
	}
	reply(w, 200, map[string]any{"participant_id": pid, "token": tok, "url": url, "room": v})
}

func (s *Server) roomGet(w http.ResponseWriter, r *http.Request) {
	if !s.roomsReady(w) {
		return
	}
	v, err := s.Rooms.Get(r.PathValue("id"), participantID(r))
	if err != nil {
		errorFor(w, err)
		return
	}
	reply(w, 200, v)
}

func (s *Server) roomConsent(w http.ResponseWriter, r *http.Request) {
	if !s.roomsReady(w) {
		return
	}
	var in struct {
		Consent bool `json:"consent"`
	}
	if !decode(w, r, &in) {
		return
	}
	v, err := s.Rooms.Consent(r.Context(), r.PathValue("id"), participantID(r), in.Consent)
	if err != nil {
		errorFor(w, err)
		return
	}
	reply(w, 200, v)
}

func (s *Server) roomLeave(w http.ResponseWriter, r *http.Request) {
	if !s.roomsReady(w) {
		return
	}
	if err := s.Rooms.Leave(r.PathValue("id"), participantID(r)); err != nil {
		errorFor(w, err)
		return
	}
	w.WriteHeader(204)
}
