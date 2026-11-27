package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func get(t *testing.T, db Pinger) (int, Response) {
	t.Helper()
	rec := httptest.NewRecorder()
	Handler(db).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	var res Response
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return rec.Code, res
}

func TestHealthWithoutDatabase(t *testing.T) {
	code, res := get(t, nil)
	if code != http.StatusOK || res.Database != "none" {
		t.Fatalf("got %d %+v", code, res)
	}
}

func TestHealthDatabaseDown(t *testing.T) {
	code, res := get(t, fakePinger{err: errors.New("boom")})
	if code != http.StatusServiceUnavailable || res.Database != "down" {
		t.Fatalf("got %d %+v", code, res)
	}
}

// TestHealthRealDatabase is the integration test: it skips unless
// TEST_DATABASE_URL is set, which `make test-api-integration` does.
func TestHealthRealDatabase(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	code, res := get(t, pool)
	if code != http.StatusOK || res.Database != "up" {
		t.Fatalf("got %d %+v", code, res)
	}
}
