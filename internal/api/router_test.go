package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MJaggz/Retrievix/internal/index"
	"github.com/MJaggz/Retrievix/internal/repository"
	"github.com/MJaggz/Retrievix/internal/search"
	"github.com/MJaggz/Retrievix/internal/service"
)

func testRouter(t *testing.T, maxBytes int64) http.Handler {
	t.Helper()
	db, err := repository.OpenSQLite("file:api?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := repository.Configure(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := repository.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	application, err := service.New(repository.NewDocumentStore(db), index.New(), search.DefaultConfig(), "")
	if err != nil {
		t.Fatal(err)
	}
	return NewRouter(Dependencies{Service: application, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), MaxRequestBytes: maxBytes})
}

func TestHealthEndpoint(t *testing.T) {
	response := perform(t, NewRouter(Dependencies{}), http.MethodGet, "/api/v1/health", nil)
	if response.Code != http.StatusOK || response.Header().Get("X-Request-ID") == "" {
		t.Fatalf("health response = %d, request ID = %q", response.Code, response.Header().Get("X-Request-ID"))
	}
}

func TestDocumentSearchAndLifecycleAPI(t *testing.T) {
	router := testRouter(t, 4096)
	payload := []byte(`{"title":"Go Search","body":"Go search engine","format":"txt"}`)
	created := perform(t, router, http.MethodPost, "/api/v1/documents", bytes.NewReader(payload))
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", created.Code, created.Body.String())
	}
	var createdEnvelope struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &createdEnvelope); err != nil {
		t.Fatal(err)
	}
	if createdEnvelope.Data.ID == "" {
		t.Fatal("create response did not include document ID")
	}
	id := createdEnvelope.Data.ID

	got := perform(t, router, http.MethodGet, "/api/v1/documents/"+id, nil)
	if got.Code != http.StatusOK {
		t.Fatalf("get status = %d", got.Code)
	}
	list := perform(t, router, http.MethodGet, "/api/v1/documents?page=1&per_page=10", nil)
	if list.Code != http.StatusOK || !bytes.Contains(list.Body.Bytes(), []byte(id)) {
		t.Fatalf("list response = %d %s", list.Code, list.Body.String())
	}
	searchResponse := perform(t, router, http.MethodGet, "/api/v1/search?q=search&per_page=1", nil)
	if searchResponse.Code != http.StatusOK || !bytes.Contains(searchResponse.Body.Bytes(), []byte(id)) {
		t.Fatalf("search response = %d %s", searchResponse.Code, searchResponse.Body.String())
	}
	autocomplete := perform(t, router, http.MethodGet, "/api/v1/autocomplete?q=sea", nil)
	if autocomplete.Code != http.StatusOK || !bytes.Contains(autocomplete.Body.Bytes(), []byte("search")) {
		t.Fatalf("autocomplete response = %d %s", autocomplete.Code, autocomplete.Body.String())
	}
	stats := perform(t, router, http.MethodGet, "/api/v1/index/stats", nil)
	if stats.Code != http.StatusOK || !bytes.Contains(stats.Body.Bytes(), []byte(`"documents":1`)) {
		t.Fatalf("stats response = %d %s", stats.Code, stats.Body.String())
	}
	metrics := perform(t, router, http.MethodGet, "/api/v1/metrics", nil)
	if metrics.Code != http.StatusOK || !bytes.Contains(metrics.Body.Bytes(), []byte(`"queries":1`)) {
		t.Fatalf("metrics response = %d %s", metrics.Code, metrics.Body.String())
	}
	duplicate := perform(t, router, http.MethodPost, "/api/v1/documents", bytes.NewReader(payload))
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d, body = %s", duplicate.Code, duplicate.Body.String())
	}
	deleted := perform(t, router, http.MethodDelete, "/api/v1/documents/"+id, nil)
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete status = %d", deleted.Code)
	}
	missing := perform(t, router, http.MethodGet, "/api/v1/documents/"+id, nil)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing status = %d", missing.Code)
	}
}

func TestAPIValidationAndUploadLimit(t *testing.T) {
	router := testRouter(t, 64)
	invalid := perform(t, router, http.MethodPost, "/api/v1/documents", bytes.NewReader([]byte(`{"body":`)))
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid JSON status = %d", invalid.Code)
	}
	large := perform(t, router, http.MethodPost, "/api/v1/documents", bytes.NewReader(bytes.Repeat([]byte("x"), 128)))
	if large.Code != http.StatusBadRequest {
		t.Fatalf("large body status = %d", large.Code)
	}
	badPage := perform(t, router, http.MethodGet, "/api/v1/search?q=test&page=0", nil)
	if badPage.Code != http.StatusBadRequest {
		t.Fatalf("bad page status = %d", badPage.Code)
	}
}

func perform(t *testing.T, handler http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, body)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	handler.ServeHTTP(recorder, request)
	return recorder
}
