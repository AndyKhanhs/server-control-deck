package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestInternalEndpoints(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://unused@127.0.0.1:1/test?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var logs bytes.Buffer
	handler := Router(pool, 100*time.Millisecond, slog.New(slog.NewJSONHandler(&logs, nil)))
	for _, tc := range []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/healthz", 200, "ok"}, {"GET", "/readyz", 503, "database_unavailable"}, {"GET", "/metrics", 200, "db_pool_connections"}, {"GET", "/unknown", 404, "not_found"}, {"POST", "/healthz", 405, "method_not_allowed"},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			logs.Reset()
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("X-Request-ID", "test-123")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			var entry struct {
				RequestID string `json:"request_id"`
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.body) || rec.Header().Get("X-Request-ID") != "test-123" || entry.RequestID != "test-123" {
				t.Fatalf("unexpected response %d or log %s", rec.Code, logs.Bytes())
			}
		})
	}
	req := httptest.NewRequest("GET", "/healthz", nil)
	req.Header.Set("X-Request-ID", "invalid id")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if !validID.MatchString(rec.Header().Get("X-Request-ID")) {
		t.Fatal("missing generated request ID")
	}
}

func TestPostgresReadiness(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	handler := Router(pool, 2*time.Second, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	for i := 0; i < 8; i++ {
		t.Run("probe", func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
			if rec.Code != 200 {
				t.Fatal(rec.Code, rec.Body.String())
			}
		})
	}
}
