-- Run this once against your database before starting the server:
--   psql $DATABASE_URL -f db/schema.sql
--
-- In production you'd use a migration tool (golang-migrate, goose, Atlas)
-- so each schema change is versioned and tracked. For learning, this file
-- is the single source of truth for your table structure.

-- uuid_generate_v4() requires the pgcrypto or uuid-ossp extension.
-- gen_random_uuid() is built-in from PostgreSQL 13+ and needs nothing.
CREATE TABLE IF NOT EXISTS users (
    id          UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100)  NOT NULL,
    email       VARCHAR(255)  NOT NULL,
    password    VARCHAR(255)  NOT NULL,       -- bcrypt hash
    role        VARCHAR(50)   NOT NULL DEFAULT 'user',
    is_active   BOOLEAN       NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

-- Unique constraint on email — the DB-level guarantee that backs the
-- service-level duplicate check. If two requests race, one gets a 23505
-- unique_violation error which the repository maps to ErrEmailAlreadyExists.
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email      ON users (email);

-- Supporting indexes for the aggregation queries and common lookups.
CREATE INDEX IF NOT EXISTS idx_users_role              ON users (role);
CREATE INDEX IF NOT EXISTS idx_users_created_at        ON users (created_at);

-- In a real e-commerce project, other modules add their own tables here
-- or in separate migration files. They reference users.id as a foreign key:
--
-- CREATE TABLE IF NOT EXISTS orders (
--     id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
--     user_id     UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
--     ...
-- );
