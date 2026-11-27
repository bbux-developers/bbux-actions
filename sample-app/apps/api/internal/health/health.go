// Package health serves the /health endpoint.
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// Pinger is anything that can check a database connection (a *pgxpool.Pool).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Response is the /health body.
type Response struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// Handler returns 200 when the API is up and its database (if any) answers,
// 503 otherwise. A nil Pinger means the app runs without a database.
func Handler(db Pinger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res := Response{Status: "ok", Database: "none"}
		code := http.StatusOK
		if db != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := db.Ping(ctx); err != nil {
				res.Status, res.Database = "degraded", "down"
				code = http.StatusServiceUnavailable
			} else {
				res.Database = "up"
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(res)
	})
}
