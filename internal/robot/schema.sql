-- Schema for the terrarobot Postgres backend.
-- Applied automatically on startup via PostgresStore's CREATE TABLE IF NOT
-- EXISTS statements — fine for a learning project with one simple schema.
-- If/when this schema needs to evolve with real migrations, reach for
-- golang-migrate instead of hand-rolled ALTERs here.

CREATE TABLE IF NOT EXISTS robots (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS parts (
    id         TEXT PRIMARY KEY,
    robot_id   TEXT NOT NULL REFERENCES robots(id) ON DELETE CASCADE,
    type       TEXT NOT NULL,
    name       TEXT NOT NULL,
    status     TEXT NOT NULL DEFAULT 'ok',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_parts_robot_id ON parts(robot_id);
