ALTER TABLE folders ADD COLUMN mark TEXT NOT NULL DEFAULT '';

CREATE TRIGGER forget_mark_of_moved_folder
AFTER UPDATE OF path ON folders WHEN old.path <> new.path
BEGIN
    UPDATE folders SET mark = '' WHERE id = new.id;
END;

CREATE TRIGGER forget_agreed_of_replaced_folder
AFTER UPDATE OF mark ON folders WHEN old.mark <> '' AND old.mark <> new.mark
BEGIN
    DELETE FROM agreed WHERE folder_id = old.id;
END;
