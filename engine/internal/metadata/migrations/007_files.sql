DROP TABLE queue;

CREATE TABLE files (
    folder_id TEXT    NOT NULL,
    path      TEXT    NOT NULL,
    size      INTEGER NOT NULL,
    modified  INTEGER NOT NULL,
    changed   INTEGER NOT NULL,
    hash      TEXT    NOT NULL,
    blocks    BLOB    NOT NULL,
    PRIMARY KEY (folder_id, path)
);

CREATE TRIGGER forget_files_of_moved_folder
AFTER UPDATE OF path ON folders WHEN old.path <> new.path
BEGIN
    DELETE FROM files WHERE folder_id = old.id;
END;

CREATE TRIGGER forget_files_of_replaced_folder
AFTER UPDATE OF mark ON folders WHEN old.mark <> '' AND old.mark <> new.mark
BEGIN
    DELETE FROM files WHERE folder_id = old.id;
END;

CREATE TRIGGER forget_files_of_removed_folder
AFTER DELETE ON folders
BEGIN
    DELETE FROM files WHERE folder_id = old.id;
END;
