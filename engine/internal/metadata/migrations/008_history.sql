CREATE TABLE history (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    time      INTEGER NOT NULL,
    kind      TEXT    NOT NULL,
    folder_id TEXT    NOT NULL,
    folder    TEXT    NOT NULL,
    device_id TEXT    NOT NULL,
    device    TEXT    NOT NULL,
    path      TEXT    NOT NULL,
    files     INTEGER NOT NULL,
    error     TEXT    NOT NULL
);

CREATE INDEX history_kind ON history (kind, id);
