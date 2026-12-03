package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"url-shortener/internal/repository"
	"url-shortener/internal/service"
)

type LinkUseCase interface {
	Create(ctx context.Context, rawURL string) (string, error)
	Resolve(ctx context.Context, code string) (string, error)
	Stats(ctx context.Context, code string) (repository.LinkStats, error)
}

type LinkHandler struct {
	svc LinkUseCase
	log *slog.Logger
}

func NewLinkHandler(svc LinkUseCase, log *slog.Logger) *LinkHandler {
	return &LinkHandler{svc: svc, log: log}
}

type createRequest struct {
	URL string `json:"url"`
}

type createResponse struct {
	Code string `json:"code"`
	URL  string `json:"url"`
}

func (h *LinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	code, err := h.svc.Create(r.Context(), strings.TrimSpace(req.URL))
	if errors.Is(err, service.ErrInvalidURL) {
		writeError(w, http.StatusBadRequest, "valid http(s) URL is required")
		return
	}
	if err != nil {
		h.log.Error("failed to create link", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, createResponse{Code: code, URL: req.URL})
}

func (h *LinkHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if code == "" || strings.Contains(code, "/") {
		http.NotFound(w, r)
		return
	}

	targetURL, err := h.svc.Resolve(r.Context(), code)
	if errors.Is(err, service.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		h.log.Error("failed to resolve link", "code", code, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	http.Redirect(w, r, targetURL, http.StatusFound)
}

func (h *LinkHandler) Stats(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	stats, err := h.svc.Stats(r.Context(), code)
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, "link not found")
		return
	}
	if err != nil {
		h.log.Error("failed to get stats", "code", code, "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, stats)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
