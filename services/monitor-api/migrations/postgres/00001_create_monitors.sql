-- +goose Up
CREATE TABLE monitors (
  id        BIGSERIAL primary key,
  url       TEXT NOT NULL,
  interval  integer not null check ("interval" > 0),
  created_at timestamptz not null default NOW(),
  updated_at timestamptz not null default NOW()
);

-- +goose Down
DROP TABLE IF EXISTS monitors;