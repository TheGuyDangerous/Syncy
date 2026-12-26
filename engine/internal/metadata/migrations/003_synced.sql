CREATE TABLE synced (
    folder_id TEXT NOT NULL,
    path      TEXT NOT NULL,
    hash      TEXT NOT NULL,
    PRIMARY KEY (folder_id, path)
);
