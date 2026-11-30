package server

import "net/http"

// Routes builds the HTTP handler with every endpoint wired to the server's handlers.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", s.rateLimit("shorten", shortenLimit, s.ShortenURL))
	mux.HandleFunc("GET /{short_code}", s.RedirectURL)
	mux.HandleFunc("GET /health", s.Health)

	return mux
}
