package server

import (
	"log"
	"math"
	"net"
	"net/http"
	"strconv"

	"github.com/go-redis/redis_rate/v10"
)

// shortenLimit is the maximum rate at which a single client can create short URLs.
var shortenLimit = redis_rate.PerMinute(10)

// rateLimit rejects requests with 429 once the client exceeds limit.
func (s *Server) rateLimit(
	name string,
	limit redis_rate.Limit,
	next http.HandlerFunc,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := "ratelimit:" + name + ":" + clientIP(r)
		res, err := s.limiter.Allow(r.Context(), key, limit)
		if err != nil {
			log.Printf("⚠️  rate limiter unavailable: %v", err)
			next(w, r)
			return
		}

		if res.Allowed == 0 {
			retryAfter := int(math.Ceil(res.RetryAfter.Seconds()))
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			writeJSONError(w, http.StatusTooManyRequests, "rate limit exceeded")
			return
		}

		next(w, r)
	}
}

// clientIP returns the client's IP address without the port.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}
