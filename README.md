# Betiny URL

![Betiny URL flow: the user submits a long URL, the Go app stores it in PostgreSQL, gets back an ID, and encodes that ID into a short code](diagram.png)

A URL shortener built as a practice project. It's based on a [NextWork project](https://nextwork.ai/projects/02a35a5b-1d8b-43ee-9982-6ceef44145e5).

## About

Betiny URL turns long URLs into short codes and redirects visitors back to the original URL.

- **Go** with the standard library's `net/http` for the HTTP server and routing.
- **PostgreSQL** as the source of truth. Each URL gets an auto-incrementing ID, which is encoded in base 62 to produce the short code.
- **Redis** for two things:
  - **Cache**: redirects check Redis first and fall back to PostgreSQL on a miss (cache-aside pattern).
  - **Rate limiter**: `POST /shorten` allows 10 requests per minute per client IP.
- **Docker** to run the app, PostgreSQL, and Redis together.

### A note on AI

I used AI tools while building this project. The main goal, though, is to understand the concepts and put them into practice, not just to end up with working code.

## API

| Method | Path            | Description                                                  |
|--------|-----------------|--------------------------------------------------------------|
| `POST` | `/shorten`      | Creates a short code for a URL. Rate limited.                |
| `GET`  | `/{short_code}` | Redirects (`302`) to the original URL, or `404` if unknown.  |
| `GET`  | `/health`       | Returns `200` when the server is running.                    |

## Running it

### Requirements

- [Docker](https://docs.docker.com/get-docker/) with Docker Compose
- [Go](https://go.dev/dl/) (only needed to run the tests)

### Start the services

```sh
docker compose up --build
```

The API is available at `http://localhost:8080`. The database schema is created automatically the first time PostgreSQL starts.

### Try it out

Check that the server is running:

```sh
curl http://localhost:8080/health
# {"status":"healthy"}
```

Shorten a URL:

```sh
curl -X POST http://localhost:8080/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://go.dev/doc/"}'
# {"short_url":"http://localhost:8080/1","short_code":"1"}
```

Follow the short URL (replace `1` with the `short_code` you got back):

```sh
curl -i http://localhost:8080/1
# HTTP/1.1 302 Found
# Location: https://go.dev/doc/
```

Check the logs. The redirect is a cache hit, because shortening the URL already stored the code in Redis:

```sh
docker compose logs web
# CACHE HIT short_code=1
```

Hit the rate limit. The 11th request within a minute returns `429 Too Many Requests`:

```sh
for i in $(seq 1 11); do
  curl -s -o /dev/null -w "%{http_code}\n" -X POST http://localhost:8080/shorten \
    -H "Content-Type: application/json" \
    -d '{"url": "https://go.dev"}'
done
```

### Run the tests

The tests use an in-memory Redis, so they don't need Docker:

```sh
go test ./...
```

### Stop and reset

```sh
docker compose down      # Stops the services and keeps the data
docker compose down -v   # Also deletes the PostgreSQL data
```

If you change `internal/store/init.sql`, run `docker compose down -v` so PostgreSQL applies the new schema on the next start.
