package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/sebeta/betiny-url/internal/base62"
)

// cacheTTL is how long a short code mapping stays in the cache before expiring.
const cacheTTL = 24 * time.Hour

// ShortenURL creates a short code for the given URL, saves it in the database,
// caches the mapping, and returns the short URL and short code.
func (s *Server) ShortenURL(w http.ResponseWriter, r *http.Request) {
	var req ShortenURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.URL == "" {
		writeJSONError(w, http.StatusBadRequest, "missing url field")
		return
	}

	ctx := r.Context()

	var id int64
	err := s.pool.QueryRow(ctx,
		"INSERT INTO urls (long_url) VALUES ($1) RETURNING id",
		req.URL,
	).Scan(&id)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to save url")
		return
	}

	shortCode := base62.Encode(id)
	if err := s.cache.Set(ctx, shortCode, req.URL, cacheTTL).Err(); err != nil {
		log.Printf("⚠️  failed to cache %s: %v", shortCode, err)
	}

	resp := ShortenURLResponse{
		ShortURL:  s.baseURL + "/" + shortCode,
		ShortCode: shortCode,
	}

	writeJSON(w, http.StatusCreated, resp)
}

// RedirectURL resolves a short code to its original URL, checking the cache
// before falling back to the database, and redirects the client to it.
func (s *Server) RedirectURL(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("short_code")
	ctx := r.Context()

	longURL, err := s.cache.Get(ctx, shortCode).Result()
	if err == nil {
		log.Printf("CACHE HIT short_code=%s", shortCode)
		http.Redirect(w, r, longURL, http.StatusFound)
		return
	}

	log.Printf("CACHE MISS short_code=%s - querying database", shortCode)
	id, err := base62.Decode(shortCode)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "short URL not found")
		return
	}

	err = s.pool.QueryRow(ctx,
		"SELECT long_url FROM urls WHERE id = $1",
		id,
	).Scan(&longURL)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "short URL not found")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "failed to look up url")
		return
	}

	if err := s.cache.Set(ctx, shortCode, longURL, cacheTTL).Err(); err != nil {
		log.Printf("⚠️  failed to cache %s: %v", shortCode, err)
	}

	http.Redirect(w, r, longURL, http.StatusFound)
}

// Health verifies whether the server is running.
func (s *Server) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, HealthResponse{Status: "healthy"})
}
