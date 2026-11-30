package server

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
)

// newTestServer returns a Server whose limiter is backed by an in-memory Redis.
func newTestServer(t *testing.T) (*Server, *miniredis.Miniredis) {
	t.Helper()

	mr := miniredis.RunT(t)
	// No retries, so the fail-open test doesn't wait on go-redis's reconnect backoff.
	client := redis.NewClient(&redis.Options{
		Addr:          mr.Addr(),
		MaxRetries:    -1,
		DialerRetries: 1,
	})
	t.Cleanup(func() { client.Close() })

	return &Server{limiter: redis_rate.NewLimiter(client)}, mr
}

// countingHandler returns a handler that records how many times it was called.
func countingHandler(calls *int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		*calls++
		w.WriteHeader(http.StatusOK)
	}
}

func doRequest(h http.HandlerFunc, remoteAddr string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/shorten", nil)
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

func TestRateLimitBlocksAfterLimit(t *testing.T) {
	s, _ := newTestServer(t)
	var calls int
	h := s.rateLimit("test", redis_rate.PerMinute(3), countingHandler(&calls))

	for i := 1; i <= 3; i++ {
		if rec := doRequest(h, "203.0.113.1:5000"); rec.Code != http.StatusOK {
			t.Fatalf("request %d: got status %d, want %d", i, rec.Code, http.StatusOK)
		}
	}

	rec := doRequest(h, "203.0.113.1:5000")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("request 4: got status %d, want %d", rec.Code, http.StatusTooManyRequests)
	}

	retryAfter, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if err != nil || retryAfter < 1 {
		t.Errorf("Retry-After = %q, want a positive number of seconds", rec.Header().Get("Retry-After"))
	}

	if calls != 3 {
		t.Errorf("next handler called %d times, want 3", calls)
	}
}

func TestRateLimitIsPerClient(t *testing.T) {
	s, _ := newTestServer(t)
	var calls int
	h := s.rateLimit("test", redis_rate.PerMinute(1), countingHandler(&calls))

	doRequest(h, "203.0.113.1:5000")

	// Same IP from a different port must share the counter.
	if rec := doRequest(h, "203.0.113.1:6000"); rec.Code != http.StatusTooManyRequests {
		t.Errorf("same IP, different port: got status %d, want %d", rec.Code, http.StatusTooManyRequests)
	}

	if rec := doRequest(h, "203.0.113.2:5000"); rec.Code != http.StatusOK {
		t.Errorf("different IP: got status %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestRateLimitIsPerName(t *testing.T) {
	s, _ := newTestServer(t)
	var calls int
	shorten := s.rateLimit("shorten", redis_rate.PerMinute(1), countingHandler(&calls))
	other := s.rateLimit("other", redis_rate.PerMinute(1), countingHandler(&calls))

	doRequest(shorten, "203.0.113.1:5000")

	if rec := doRequest(other, "203.0.113.1:5000"); rec.Code != http.StatusOK {
		t.Errorf("different name: got status %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestRateLimitFailsOpenWhenRedisIsDown(t *testing.T) {
	s, mr := newTestServer(t)
	var calls int
	h := s.rateLimit("test", redis_rate.PerMinute(1), countingHandler(&calls))

	mr.Close()

	for i := 1; i <= 3; i++ {
		if rec := doRequest(h, "203.0.113.1:5000"); rec.Code != http.StatusOK {
			t.Fatalf("request %d: got status %d, want %d", i, rec.Code, http.StatusOK)
		}
	}

	if calls != 3 {
		t.Errorf("next handler called %d times, want 3", calls)
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		remoteAddr string
		want       string
	}{
		{"203.0.113.1:5000", "203.0.113.1"},
		{"[2001:db8::1]:5000", "2001:db8::1"},
		{"203.0.113.1", "203.0.113.1"},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = tt.remoteAddr
		if got := clientIP(req); got != tt.want {
			t.Errorf("clientIP(%q) = %q, want %q", tt.remoteAddr, got, tt.want)
		}
	}
}
