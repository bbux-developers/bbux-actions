// sample-app: the smallest app the bbux release flow can run (cms-design/20
// § Release flow). It meets the runtime contract (cms-design/21): listens on
// $PORT, answers /health, logs to stdout. bbux-actions' release.yml builds it
// from the Dockerfile and bbux runs it on bbux-apps.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, "sample-app %s on %s\n", orDash(os.Getenv("BBUX_ENV")), orDash(os.Getenv("APP_BASE_URL")))
	})
	log.Printf("sample-app listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
