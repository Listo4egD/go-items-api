package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

func ServerStart(addr string, timeOut time.Duration) http.Handler {
	mux := http.NewServeMux()
	s := NewStore()
	m := NewMetrics()

	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.Context().Err() != nil {
			return
		}

		reqId := GetRequestID(r.Context())
		slog.Info("Request processing", "request_id", reqId)

		id := r.PathValue("id")
		item, ok := s.Get(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})
			return
		}

		writeJSON(w, http.StatusOK, item)
	})

	mux.HandleFunc("GET /items", func(w http.ResponseWriter, r *http.Request) {
		if r.Context().Err() != nil {
			return
		}

		reqId := GetRequestID(r.Context())
		slog.Info("Request processing", "request_id", reqId)

		q := r.URL.Query()
		lim := q.Get("limit")
		l, _ := strconv.Atoi(lim)
		items := s.List(l)

		if len(items) == 0 {
			writeJSON(w, http.StatusOK, map[string]string{"error": "list is empty"})

			return
		}

		writeJSON(w, http.StatusOK, items)
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Context().Err() != nil {
			return
		}

		reqId := GetRequestID(r.Context())
		slog.Info("Request processing", "request_id", reqId)

		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		if r.Context().Err() != nil {
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"requests_total": m.RequestsTotal.Load(),
			"errors_total":   m.ErrorsTotal.Load(),
			"panics_total":   m.PanicsTotal.Load(),
			"inflight":       m.Inflight.Load(),
		})

		// writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("POST /items", func(w http.ResponseWriter, r *http.Request) {
		if r.Context().Err() != nil {
			return
		}

		reqId := GetRequestID(r.Context())
		slog.Info("Request processing", "request_id", reqId)

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var data Item
		defer r.Body.Close()

		if err := dec.Decode(&data); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})

			return
		}

		item, err := s.Create(data.Name)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "item not saved"})

			return
		}

		writeJSON(w, http.StatusCreated, item)
	})

	mux.HandleFunc("DELETE /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.Context().Err() != nil {
			return
		}

		reqId := GetRequestID(r.Context())
		slog.Info("Request processing", "request_id", reqId)

		id := r.PathValue("id")

		ok := s.Delete(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "item not found"})

			return
		}

		writeJSON(w, http.StatusNoContent, map[string]string{"success": "1"})
	})

	// Порядок: RequestID → Logger → Recovery → Timeout → mux
	// RequestID снаружи, чтобы ID был в контексте для лога.
	// Recovery снаружи Timeout, чтобы паника в хендлере (в т.ч. по таймауту) была поймана.
	// Timeout внутри Recovery, потому что recovery должен ловить паники, а не сам таймаутиться.
	handler := ChainHandlers(mux, requestIDMiddleware(m), loggingMiddleware, recoveryMiddleware, timeoutMiddleware(timeOut))

	return handler
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response failed", "err", err)
	}
}
