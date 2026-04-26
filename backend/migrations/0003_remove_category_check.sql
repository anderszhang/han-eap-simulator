-- Remove CHECK constraint on equipment_models.category (SQLite workaround)
CREATE TABLE equipment_models_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    vendor_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    category TEXT NOT NULL,
    description TEXT DEFAULT '',
    user_id INTEGER NOT NULL,
    create_time TEXT NOT NULL DEFAULT (datetime('now', 'localtime')),
    update_time TEXT NOT NULL DEFAULT (datetime('now', 'localtime')),
    FOREIGN KEY (vendor_id) REFERENCES vendors(id)
);

INSERT INTO equipment_models_new SELECT * FROM equipment_models;
DROP TABLE equipment_models;
ALTER TABLE equipment_models_new RENAME TO equipment_models;
