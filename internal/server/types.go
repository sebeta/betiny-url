package server

// ShortenURLRequest is the payload for shortening a URL.
type ShortenURLRequest struct {
	URL string `json:"url"`
}

// ShortenURLResponse is the response for shortening a URL.
type ShortenURLResponse struct {
	ShortURL  string `json:"short_url"`
	ShortCode string `json:"short_code"`
}

// HealthResponse is the response when verifying the server is running.
type HealthResponse struct {
	Status string `json:"status"`
}
