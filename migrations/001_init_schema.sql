-- Users table
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password TEXT NOT NULL,
    role_id INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (role_id) REFERENCES roles (id)
);

-- Roles table
CREATE TABLE IF NOT EXISTS roles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Equipment table
CREATE TABLE IF NOT EXISTS equipment (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    mode TEXT NOT NULL CHECK(mode IN ('active', 'passive')),
    eqp_name TEXT NOT NULL,
    ip TEXT,
    port INTEGER NOT NULL CHECK(port > 0 AND port <= 65535),
    t3 INTEGER NOT NULL DEFAULT 45 CHECK(t3 >= 0 AND t3 <= 9999),
    t5 INTEGER NOT NULL DEFAULT 10 CHECK(t5 >= 0 AND t5 <= 9999),
    t6 INTEGER NOT NULL DEFAULT 60 CHECK(t6 >= 0 AND t6 <= 9999),
    t7 INTEGER NOT NULL DEFAULT 20 CHECK(t7 >= 0 AND t7 <= 9999),
    t8 INTEGER NOT NULL DEFAULT 10 CHECK(t8 >= 0 AND t8 <= 9999),
    device_id INTEGER NOT NULL DEFAULT 0 CHECK(device_id >= 0 AND device_id <= 9999),
    description TEXT,
    user_id INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id)
);

-- SML nodes table
CREATE TABLE IF NOT EXISTS sml_nodes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    type TEXT NOT NULL CHECK(type IN ('folder', 'sml')),
    name TEXT NOT NULL CHECK(length(name) <= 30),
    parent_id INTEGER,
    content TEXT,
    user_id INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (parent_id) REFERENCES sml_nodes (id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users (id)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_equipment_user_id ON equipment(user_id);
CREATE INDEX IF NOT EXISTS idx_equipment_mode ON equipment(mode);
CREATE INDEX IF NOT EXISTS idx_sml_nodes_user_id ON sml_nodes(user_id);
CREATE INDEX IF NOT EXISTS idx_sml_nodes_parent_id ON sml_nodes(parent_id);
CREATE INDEX IF NOT EXISTS idx_users_role_id ON users(role_id);
