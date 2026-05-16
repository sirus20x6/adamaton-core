CREATE SCHEMA IF NOT EXISTS pgutil_smoke;

CREATE TABLE pgutil_smoke.sentinel (
    id    BIGSERIAL PRIMARY KEY,
    label TEXT NOT NULL DEFAULT ''
);
