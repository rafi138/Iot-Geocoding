package middleware

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"

	_ "github.com/mattn/go-sqlite3"
	"geocoding-api/internal/models"
)

type AuthMiddleware struct {
	db *sql.DB
}

func NewAuthMiddleware(dbPath string) (*AuthMiddleware, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	am := &AuthMiddleware{db: db}
	if err := am.initDB(); err != nil {
		return nil, err
	}

	return am, nil
}

func (am *AuthMiddleware) initDB() error {
	query := `
	CREATE TABLE IF NOT EXISTS api_keys (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		enabled BOOLEAN DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_api_key ON api_keys(key);
	`
	_, err := am.db.Exec(query)
	return err
}

func (am *AuthMiddleware) ValidateAPIKey(apiKey string) bool {
	var enabled bool
	err := am.db.QueryRow("SELECT enabled FROM api_keys WHERE key = ?", apiKey).Scan(&enabled)
	if err != nil || !enabled {
		return false
	}
	return true
}

func (am *AuthMiddleware) CreateAPIKey(name string) (string, error) {
	key := generateAPIKey()
	_, err := am.db.Exec("INSERT INTO api_keys (key, name, enabled) VALUES (?, ?, 1)", key, name)
	if err != nil {
		return "", err
	}
	return key, nil
}

func (am *AuthMiddleware) ListAPIKeys() ([]models.APIKey, error) {
	rows, err := am.db.Query("SELECT id, key, name, enabled, created_at FROM api_keys ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []models.APIKey
	for rows.Next() {
		var k models.APIKey
		if err := rows.Scan(&k.ID, &k.Key, &k.Name, &k.Enabled, &k.CreatedAt); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, nil
}

func (am *AuthMiddleware) ToggleAPIKey(id int64) error {
	_, err := am.db.Exec("UPDATE api_keys SET enabled = NOT enabled WHERE id = ?", id)
	return err
}

func (am *AuthMiddleware) DeleteAPIKey(id int64) error {
	_, err := am.db.Exec("DELETE FROM api_keys WHERE id = ?", id)
	return err
}

func (am *AuthMiddleware) RequireAPIKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.URL.Query().Get("key")
		if apiKey == "" {
			apiKey = r.Header.Get("X-API-Key")
		}

		if apiKey == "" {
			respondJSON(w, http.StatusUnauthorized, models.ErrorResponse{Error: "API key required"})
			return
		}

		if !am.ValidateAPIKey(apiKey) {
			respondJSON(w, http.StatusUnauthorized, models.ErrorResponse{Error: "Invalid or disabled API key"})
			return
		}

		next(w, r)
	}
}

func (am *AuthMiddleware) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.URL.Query().Get("admin_key")
		if apiKey == "" {
			apiKey = r.Header.Get("X-Admin-Key")
		}

		adminKey := os.Getenv("ADMIN_API_KEY")
		if apiKey == "" || apiKey != adminKey {
			respondJSON(w, http.StatusUnauthorized, models.ErrorResponse{Error: "Invalid admin key"})
			return
		}

		next(w, r)
	}
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func generateAPIKey() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte("fallback-key-generation-error"))
	}
	return hex.EncodeToString(b)
}
