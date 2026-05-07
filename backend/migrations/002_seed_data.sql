-- Roles
INSERT INTO roles (id, name, description, created_at) VALUES
(1, 'admin', 'Administrator role with full access', CURRENT_TIMESTAMP),
(2, 'user', 'User role', CURRENT_TIMESTAMP);

-- Users
INSERT INTO users (username, password, role_id) VALUES
('admin', 'Forever211', 1),
('PXJ158', 'eap123', 2);
