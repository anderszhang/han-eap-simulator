-- Roles
INSERT INTO roles (id, name, description, created_at) VALUES
(1, 'admin', 'Administrator role with full access', CURRENT_TIMESTAMP),
(2, 'operator', 'Operator role for equipment management', CURRENT_TIMESTAMP),
(3, 'viewer', 'Viewer role with read-only access', CURRENT_TIMESTAMP);

-- Users
INSERT INTO users (username, password, role_id) VALUES
('admin', '123456', 1),
('operator1', '123456', 2),
('operator2', '123456', 2),
('viewer1', '123456', 3);
