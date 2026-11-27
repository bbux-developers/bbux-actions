// Command api is the sample-app's only Go entrypoint. It exists to exercise
// bbux-actions' checks.yml, so it does the least a gold-standard API does:
// serve /health, and report whether its database answers.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/bbux-developers/bbux-actions/sample-app/apps/api/internal/health"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	var pinger health.Pinger
	if url := os.Getenv("DATABASE_URL"); url != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		pool, err := pgxpool.New(ctx, url)
		cancel()
		if err != nil {
			log.Fatalf("database: %v", err)
		}
		defer pool.Close()
		pinger = pool
	}

	mux := http.NewServeMux()
	mux.Handle("GET /health", health.Handler(pinger))

	srv := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("api listening on :%s", port)
	log.Fatal(srv.ListenAndServe())
}
