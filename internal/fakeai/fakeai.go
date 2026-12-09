// Package fakeai is a tiny OpenAI-compatible stand-in for /audio/transcriptions and
// /chat/completions. It returns a fixed sample conversation and a deterministic note,
// so the whole pipeline can be tried (and tested) without any API key or real speech.
// It never looks at the audio content. Use it only for demos and tests.
package fakeai

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Sample lines (fictional business call, Japanese).
var sample = []struct {
	start, end float64
	text       string
}{
	{0.0, 4.0, "お疲れさまです。来月の展示会の件で確認したいことがあります。"},
	{4.0, 8.5, "ブースの見積もりは税込み 48 万円で進めることに決めましょう。"},
	{8.5, 13.0, "では、パンフレットの最終稿は私が金曜日までに送ります。"},
	{13.0, 17.5, "次の打ち合わせは来週火曜日の 15 時、オンラインでお願いします。"},
	{17.5, 20.0, "搬入の時間はまだ未定なので、主催者に確認しておきます。"},
}

// Handler serves the fake API under /v1.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/models", func(w http.ResponseWriter, r *http.Request) {
		reply(w, map[string]any{"object": "list", "data": []map[string]string{{"id": "fake-whisper", "object": "model"}, {"id": "fake-llm", "object": "model"}}})
	})
	mux.HandleFunc("POST /v1/audio/transcriptions", transcribe)
	mux.HandleFunc("POST /v1/chat/completions", complete)
	return mux
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func transcribe(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		http.Error(w, `{"error":{"message":"bad form"}}`, http.StatusBadRequest)
		return
	}
	segs := []map[string]any{}
	text := []string{}
	for _, s := range sample {
		segs = append(segs, map[string]any{"start": s.start, "end": s.end, "text": s.text})
		text = append(text, s.text)
	}
	out := map[string]any{"text": strings.Join(text, ""), "language": "japanese", "duration": 20.0}
	if r.FormValue("response_format") == "verbose_json" {
		out["segments"] = segs
	}
	reply(w, out)
}

func complete(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&in) != nil || len(in.Messages) < 2 {
		http.Error(w, `{"error":{"message":"bad request"}}`, http.StatusBadRequest)
		return
	}
	system, user := in.Messages[0].Content, in.Messages[len(in.Messages)-1].Content
	var content string
	switch {
	case strings.Contains(system, "You translate"):
		content = user // already in the target language for this demo
	case strings.Contains(system, "notes assistant"):
		content = "（デモ回答）ブースの見積もりは税込み 48 万円で進めることになっています [1]。"
	default:
		content = analysis(user)
	}
	reply(w, map[string]any{
		"id": "fake", "object": "chat.completion", "model": "fake-llm",
		"choices": []map[string]any{{"index": 0, "finish_reason": "stop", "message": map[string]any{"role": "assistant", "content": content}}},
	})
}

// analysis builds a note whose evidence points at the transcript lines it was given.
func analysis(user string) string {
	var lines []struct {
		Start int64  `json:"start_ms"`
		Text  string `json:"text"`
	}
	_ = json.Unmarshal([]byte(user), &lines)
	at := func(i int) int64 {
		if len(lines) == 0 {
			return 0
		}
		if i >= len(lines) {
			i = len(lines) - 1
		}
		return lines[i].Start
	}
	return fmt.Sprintf(`{"title":"展示会の準備","headline":"ブース見積もり 48 万円で決定、金曜までに最終稿",
"summary":"来月の展示会の準備について話しました。ブースの見積もりは税込み 48 万円で進めることに決まりました。パンフレットの最終稿は金曜日までに送ります。次回の打ち合わせは来週火曜日 15 時です。",
"decisions":[{"text":"ブースの見積もり（税込み 48 万円）で進める","evidence_ms":%d}],
"tasks":[{"text":"パンフレットの最終稿を送る","owner":"unknown","due_text":"金曜日まで","evidence_ms":%d}],
"appointments":[{"what":"次回の打ち合わせ","when_text":"来週火曜日 15 時","place":"オンライン","evidence_ms":%d}],
"figures":[{"label":"ブース見積もり","value":"税込み 48 万円","evidence_ms":%d}],
"open_questions":[{"text":"搬入の時間（主催者に確認）","owner":"unknown","evidence_ms":%d}]}`,
		at(1), at(2), at(3), at(1), at(4))
}
