package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/kruckenberg/precis/internal/domain"
	"github.com/kruckenberg/precis/internal/forge"
	"github.com/kruckenberg/precis/internal/review"
	"github.com/kruckenberg/precis/internal/webui"
)

// Server exposes the review brief, file context, Q&A, and embedded UI.
type Server struct {
	Service  *review.Service
	Brief    domain.ReviewBrief
	Resolved forge.ResolvedRange

	mu sync.RWMutex
}

func New(svc *review.Service, brief domain.ReviewBrief, resolved forge.ResolvedRange) *Server {
	return &Server{Service: svc, Brief: brief, Resolved: resolved}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/status", s.handleStatus)
	mux.HandleFunc("GET /api/brief", s.handleBrief)
	mux.HandleFunc("GET /api/context", s.handleContext)
	mux.HandleFunc("GET /api/file", s.handleFile)
	mux.HandleFunc("POST /api/ask", s.handleAsk)
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.Handle("/", webui.Handler())
	return withLoopbackHeaders(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.Brief.Provider)
}

func (s *Server) handleBrief(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	writeJSON(w, http.StatusOK, s.Brief)
}

func (s *Server) handleContext(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	side := r.URL.Query().Get("side")
	if path == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	if side == "" {
		side = "head"
	}
	if side != "base" && side != "head" {
		writeError(w, http.StatusBadRequest, "side must be base or head")
		return
	}
	start := queryInt(r, "start", 1)
	end := queryInt(r, "end", 0)
	slice, err := s.Service.Context(r.Context(), s.Resolved, path, side, start, end)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, slice)
}

func (s *Server) handleFile(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	q.Set("start", "1")
	q.Set("end", "0")
	r.URL.RawQuery = q.Encode()
	s.handleContext(w, r)
}

func (s *Server) handleAsk(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Question string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	s.mu.RLock()
	brief := s.Brief
	s.mu.RUnlock()
	answer, err := s.Service.Ask(r.Context(), brief, body.Question)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, answer)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	_, _ = fmt.Fprintf(w, "event: ready\ndata: {\"briefId\":%q}\n\n", s.Brief.ID)
	flusher.Flush()
	<-r.Context().Done()
}

func queryInt(r *http.Request, key string, fallback int) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func withLoopbackHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && !isLoopbackOrigin(origin) {
			writeError(w, http.StatusForbidden, "cross-origin requests are rejected")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackOrigin(origin string) bool {
	return strings.HasPrefix(origin, "http://127.0.0.1") ||
		strings.HasPrefix(origin, "http://localhost") ||
		strings.HasPrefix(origin, "http://[::1]")
}
