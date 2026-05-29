package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"geocoding-api/internal/config"
	"geocoding-api/internal/handlers"
	"geocoding-api/internal/middleware"
	"geocoding-api/internal/nominatim"
)

//go:embed web
var webFS embed.FS

func main() {
	cfg := config.Load()

	auth, err := middleware.NewAuthMiddleware(cfg.SQLitePath)
	if err != nil {
		log.Fatalf("Failed to initialize auth: %v", err)
	}

	nc := nominatim.NewClient(cfg.NominatimURL)
	h := handlers.New(nc, auth)
	rl := middleware.NewRateLimiter(cfg.RateLimitRPM)

	r := mux.NewRouter()

	// Public endpoints (API key + rate limit)
	r.HandleFunc("/reverse", auth.RequireAPIKey(rl.Middleware(h.Reverse))).Methods("GET")
	r.HandleFunc("/search", auth.RequireAPIKey(rl.Middleware(h.Search))).Methods("GET")
	r.HandleFunc("/lookup", auth.RequireAPIKey(rl.Middleware(h.Lookup))).Methods("GET")

	// Admin endpoints (admin key)
	r.HandleFunc("/admin/keys", auth.RequireAdmin(h.CreateAPIKey)).Methods("POST")
	r.HandleFunc("/admin/keys", auth.RequireAdmin(h.ListAPIKeys)).Methods("GET")
	r.HandleFunc("/admin/keys/toggle", auth.RequireAdmin(h.ToggleAPIKey)).Methods("PUT")
	r.HandleFunc("/admin/keys", auth.RequireAdmin(h.DeleteAPIKey)).Methods("DELETE")

	// Health check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	}).Methods("GET")

	// Web UI (served from embedded filesystem)
	webSubFS, _ := fs.Sub(webFS, "web")
	r.Handle("/", http.FileServer(http.FS(webSubFS)))
	r.Handle("/ui", http.RedirectHandler("/", http.StatusFound))

	addr := ":" + cfg.ServerPort
	log.Printf("API gateway on %s -> Nominatim %s", addr, cfg.NominatimURL)
	log.Printf("Rate limit: %d req/min per key", cfg.RateLimitRPM)
	log.Printf("Web UI: http://localhost%s", addr)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
