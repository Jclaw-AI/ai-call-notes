// Command fakeai serves a fake OpenAI-compatible API (fixed sample transcript and note)
// for demos and smoke tests without API keys. See internal/fakeai.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Jclaw-AI/ai-call-notes/internal/fakeai"
)

func main() {
	addr := os.Getenv("FAKEAI_ADDR")
	if addr == "" {
		addr = ":9090"
	}
	log.Printf("fakeai: listening on %s (demo data only)", addr)
	log.Fatal(http.ListenAndServe(addr, fakeai.Handler()))
}
