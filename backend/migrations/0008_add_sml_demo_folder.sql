INSERT INTO sml_nodes (type, name, parent_id, content, user_id, template, node_type)
SELECT 'folder', 'SML_Demo', NULL, '', 1, 1, ''
WHERE NOT EXISTS (SELECT 1 FROM sml_nodes WHERE name = 'SML_Demo' AND type = 'folder');

UPDATE sml_nodes SET template = 1 WHERE name IN ('SML_EQP_Micro', 'SML_Host_Micro', 'SML_Demo');
