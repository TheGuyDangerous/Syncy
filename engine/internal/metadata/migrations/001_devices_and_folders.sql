CREATE TABLE devices (
    id        TEXT PRIMARY KEY,
    name      TEXT    NOT NULL DEFAULT '',
    trusted   INTEGER NOT NULL DEFAULT 0,
    last_seen INTEGER NOT NULL DEFAULT 0,
    added_at  INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE folders (
    id        TEXT PRIMARY KEY,
    label     TEXT    NOT NULL DEFAULT '',
    path      TEXT    NOT NULL,
    direction TEXT    NOT NULL DEFAULT 'sendreceive',
    paused    INTEGER NOT NULL DEFAULT 0,
    added_at  INTEGER NOT NULL DEFAULT 0
);
