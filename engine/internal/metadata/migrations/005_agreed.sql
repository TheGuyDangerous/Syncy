DROP TABLE synced;

CREATE TABLE agreed (
    folder_id  TEXT    NOT NULL,
    device_id  TEXT    NOT NULL,
    path       TEXT    NOT NULL,
    hash       TEXT    NOT NULL,
    time_here  INTEGER NOT NULL,
    time_there INTEGER NOT NULL,
    PRIMARY KEY (folder_id, device_id, path)
) WITHOUT ROWID;

CREATE TRIGGER forget_agreed_of_moved_folder
AFTER UPDATE OF path ON folders WHEN old.path <> new.path
BEGIN
    DELETE FROM agreed WHERE folder_id = old.id;
END;

CREATE TRIGGER forget_agreed_of_removed_folder
AFTER DELETE ON folders
BEGIN
    DELETE FROM agreed WHERE folder_id = old.id;
END;

CREATE TRIGGER forget_agreed_of_removed_device
AFTER DELETE ON devices
BEGIN
    DELETE FROM agreed WHERE device_id = old.id;
END;
