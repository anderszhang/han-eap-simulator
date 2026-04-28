ALTER TABLE sml_nodes ADD COLUMN template INTEGER NOT NULL DEFAULT 0;
UPDATE sml_nodes SET template = 1 WHERE name = 'SML demo' AND parent_id IS NULL;
