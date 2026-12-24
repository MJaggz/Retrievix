package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/MJaggz/Retrievix/internal/document"
	"github.com/MJaggz/Retrievix/internal/repository"
	"github.com/MJaggz/Retrievix/internal/search"
	"github.com/MJaggz/Retrievix/internal/service"
)

type Dependencies struct {
	Service         *service.Service
	Logger          *slog.Logger
	RequestTimeout  time.Duration
	MaxRequestBytes int64
}

type Handler struct {
	service         *service.Service
	logger          *slog.Logger
	requestTimeout  time.Duration
	maxRequestBytes int64
}

func NewRouter(dependencies Dependencies) http.Handler {
	if dependencies.Logger == nil {
		dependencies.Logger = slog.Default()
	}
	if dependencies.RequestTimeout <= 0 {
		dependencies.RequestTimeout = 5 * time.Second
	}
	if dependencies.MaxRequestBytes <= 0 {
		dependencies.MaxRequestBytes = 1 << 20
	}
	handler := &Handler{service: dependencies.Service, logger: dependencies.Logger, requestTimeout: dependencies.RequestTimeout, maxRequestBytes: dependencies.MaxRequestBytes}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", handler.health)
	mux.HandleFunc("GET /api/v1/ready", handler.ready)
	mux.HandleFunc("POST /api/v1/documents", handler.ingest)
	mux.HandleFunc("GET /api/v1/documents", handler.listDocuments)
	mux.HandleFunc("GET /api/v1/documents/{id}", handler.getDocument)
	mux.HandleFunc("DELETE /api/v1/documents/{id}", handler.deleteDocument)
	mux.HandleFunc("GET /api/v1/search", handler.search)
	mux.HandleFunc("GET /api/v1/autocomplete", handler.autocomplete)
	mux.HandleFunc("GET /api/v1/index/stats", handler.indexStats)
	mux.HandleFunc("GET /api/v1/metrics", handler.metrics)
	mux.Handle("/", http.HandlerFunc(handler.notFound))
	return handler.logging(handler.timeout(mux))
}

type ingestRequest struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	SourceURI string `json:"source_uri"`
	Format    string `json:"format"`
}

type documentResponse struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Body        string    `json:"body"`
	SourceURI   string    `json:"source_uri,omitempty"`
	Format      string    `json:"format"`
	MIMEType    string    `json:"mime_type"`
	ByteSize    int64     `json:"byte_size"`
	TokenCount  int       `json:"token_count"`
	ContentHash string    `json:"content_hash"`
	CreatedAt   time.Time `json:"created_at"`
	ModifiedAt  time.Time `json:"modified_at"`
}

func newDocumentResponse(doc document.Document) documentResponse {
	return documentResponse{ID: doc.ID, Title: doc.Title, Body: doc.Body, SourceURI: doc.Path, Format: strings.TrimPrefix(doc.Extension, "."), MIMEType: doc.MIMEType, ByteSize: doc.ByteSize, TokenCount: doc.TokenCount, ContentHash: doc.ContentHash, CreatedAt: doc.CreatedAt, ModifiedAt: doc.ModifiedAt}
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *Handler) ready(w http.ResponseWriter, _ *http.Request) {
	if h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "service is not initialized")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
}

func (h *Handler) ingest(w http.ResponseWriter, r *http.Request) {
	if h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "service is not initialized")
		return
	}
	var request ingestRequest
	if decodeJSON(w, r, &request, h.maxRequestBytes) != nil {
		return
	}
	if len(request.Title) > 256 || len(request.SourceURI) > 2048 || len(request.Format) > 16 {
		writeError(w, http.StatusBadRequest, "invalid_request", "document metadata exceeds allowed limits")
		return
	}
	doc, err := h.service.Ingest(r.Context(), service.IngestRequest{Title: request.Title, Body: request.Body, SourceURI: request.SourceURI, Format: request.Format})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSONStatus(w, http.StatusCreated, map[string]any{"data": newDocumentResponse(doc)})
}

func (h *Handler) getDocument(w http.ResponseWriter, r *http.Request) {
	if h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "service is not initialized")
		return
	}
	doc, err := h.service.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if doc.ID == "" {
		writeError(w, http.StatusNotFound, "not_found", "document not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": newDocumentResponse(doc)})
}

func (h *Handler) listDocuments(w http.ResponseWriter, r *http.Request) {
	if h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "service is not initialized")
		return
	}
	page, perPage, err := pagination(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_pagination", err.Error())
		return
	}
	result, err := h.service.List(r.Context(), page, perPage)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	responses := make([]documentResponse, 0, len(result.Documents))
	for _, doc := range result.Documents {
		responses = append(responses, newDocumentResponse(doc))
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"documents": responses, "page": result.Page, "per_page": result.PerPage, "has_more": result.HasMore}})
}

func (h *Handler) deleteDocument(w http.ResponseWriter, r *http.Request) {
	if h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "service is not initialized")
		return
	}
	deleted, err := h.service.Delete(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "not_found", "document not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"deleted": true}})
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	if h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "service is not initialized")
		return
	}
	if len(r.URL.Query().Get("q")) > 1024 {
		writeError(w, http.StatusBadRequest, "invalid_query", "query is too long")
		return
	}
	page, perPage, err := pagination(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_pagination", err.Error())
		return
	}
	result, err := h.service.Search(r.Context(), r.URL.Query().Get("q"), page, perPage)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": result})
}

func (h *Handler) autocomplete(w http.ResponseWriter, r *http.Request) {
	if h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "service is not initialized")
		return
	}
	prefix := r.URL.Query().Get("q")
	if strings.TrimSpace(prefix) == "" {
		writeError(w, http.StatusBadRequest, "invalid_query", "autocomplete prefix is required")
		return
	}
	if len(prefix) > 128 {
		writeError(w, http.StatusBadRequest, "invalid_request", "autocomplete prefix is too long")
		return
	}
	limit := 10
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 50 {
			writeError(w, http.StatusBadRequest, "invalid_limit", "limit must be between 1 and 50")
			return
		}
		limit = parsed
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": h.service.Autocomplete(prefix, limit)})
}

func (h *Handler) indexStats(w http.ResponseWriter, _ *http.Request) {
	if h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "service is not initialized")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": h.service.Stats()})
}

func (h *Handler) metrics(w http.ResponseWriter, _ *http.Request) {
	if h.service == nil {
		writeError(w, http.StatusServiceUnavailable, "not_ready", "service is not initialized")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": h.service.Metrics()})
}

func (h *Handler) notFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "endpoint not found")
}

func (h *Handler) timeout(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), h.requestTimeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *Handler) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("%d", started.UnixNano())
		}
		w.Header().Set("X-Request-ID", requestID)
		wrapped := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(wrapped, r)
		h.logger.Info("http request", "method", r.Method, "path", r.URL.Path, "status", wrapped.status, "duration_ms", time.Since(started).Milliseconds(), "request_id", requestID)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func pagination(r *http.Request) (int, int, error) {
	page, perPage := 1, 20
	var err error
	if value := r.URL.Query().Get("page"); value != "" {
		page, err = strconv.Atoi(value)
		if err != nil || page < 1 || page > 10000 {
			return 0, 0, errors.New("page must be a positive integer")
		}
	}
	if value := r.URL.Query().Get("per_page"); value != "" {
		perPage, err = strconv.Atoi(value)
		if err != nil || perPage < 1 || perPage > 100 {
			return 0, 0, errors.New("per_page must be between 1 and 100")
		}
	}
	return page, perPage, nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any, maxBytes int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must contain one JSON object")
		return errors.New("multiple JSON values")
	} else if !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must contain one JSON object")
		return err
	}
	return nil
}

func writeServiceError(w http.ResponseWriter, err error) {
	status, code := http.StatusInternalServerError, "internal_error"
	var duplicate *repository.DuplicateError
	switch {
	case errors.Is(err, document.ErrEmptyDocument), errors.Is(err, document.ErrMalformedDocument), errors.Is(err, document.ErrUnsupportedFormat), errors.Is(err, search.ErrEmptyQuery), errors.Is(err, search.ErrInvalidQuery), errors.Is(err, service.ErrInvalidPagination):
		status, code = http.StatusBadRequest, "invalid_request"
	case errors.As(err, &duplicate):
		status, code = http.StatusConflict, "duplicate_document"
	}
	writeError(w, status, code, err.Error())
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSONStatus(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	writeJSONStatus(w, status, value)
}

func writeJSONStatus(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
