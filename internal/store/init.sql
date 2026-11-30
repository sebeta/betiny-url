-- Database schema, not used by the Go code. docker-compose.yml mounts this file
-- into the Postgres container's /docker-entrypoint-initdb.d/, and Postgres runs it
-- only on first startup, when the postgres_data volume is empty. Later changes here
-- are not applied until the volume is removed with `docker compose down -v`,
-- which also deletes all data.
CREATE TABLE IF NOT EXISTS urls (
    id SERIAL PRIMARY KEY,
    long_url TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
