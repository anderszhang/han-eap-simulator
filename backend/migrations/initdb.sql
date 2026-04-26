PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS roles (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    name TEXT UNIQUE NOT NULL,
    description TEXT,
    create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS users (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password TEXT NOT NULL,
    role_id INTEGER NOT NULL DEFAULT 1,
    FOREIGN KEY (role_id) REFERENCES roles (id)
);

CREATE TABLE IF NOT EXISTS engine (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    mode TEXT NOT NULL CHECK(mode IN ('active', 'passive')),
    engine_name TEXT NOT NULL,
    ip TEXT,
    port INTEGER NOT NULL CHECK(port > 0 AND port <= 65535),
    t3 INTEGER NOT NULL DEFAULT 45 CHECK(t3 >= 0 AND t3 <= 9999),
    t5 INTEGER NOT NULL DEFAULT 10 CHECK(t5 >= 0 AND t5 <= 9999),
    t6 INTEGER NOT NULL DEFAULT 60 CHECK(t6 >= 0 AND t6 <= 9999),
    t7 INTEGER NOT NULL DEFAULT 20 CHECK(t7 >= 0 AND t7 <= 9999),
    t8 INTEGER NOT NULL DEFAULT 10 CHECK(t8 >= 0 AND t8 <= 9999),
    device_id INTEGER NOT NULL DEFAULT 0 CHECK(device_id >= 0 AND device_id <= 9999),
    description TEXT,
    checklist_id INTEGER DEFAULT NULL,
    user_id INTEGER NOT NULL DEFAULT 1,
    create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (checklist_id) REFERENCES checklists (id) ON DELETE SET NULL,
    FOREIGN KEY (user_id) REFERENCES users (id)
);

CREATE TABLE IF NOT EXISTS sml_nodes (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    type TEXT NOT NULL CHECK(type IN ('folder', 'sml')),
    name TEXT NOT NULL CHECK(length(name) <= 100),
    parent_id INTEGER,
    content TEXT,
    user_id INTEGER NOT NULL DEFAULT 1,
    create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (parent_id) REFERENCES sml_nodes (id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users (id)
);

CREATE TABLE IF NOT EXISTS auto_reply (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    sx_fy TEXT NOT NULL,
    match TEXT DEFAULT '',
    engine_id INTEGER,
    variables TEXT DEFAULT '',
    sml_id INTEGER,
    reply TEXT DEFAULT '',
    user_id INTEGER NOT NULL DEFAULT 1,
    create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (engine_id) REFERENCES engine (id) ON DELETE SET NULL,
    FOREIGN KEY (sml_id) REFERENCES sml_nodes (id) ON DELETE SET NULL,
    FOREIGN KEY (user_id) REFERENCES users (id)
);

CREATE TABLE IF NOT EXISTS flow (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT DEFAULT '',
    step_interval INTEGER DEFAULT 500,
    published INTEGER NOT NULL DEFAULT 0,
    edges TEXT DEFAULT '',
    comm_mode TEXT NOT NULL DEFAULT 'active',
    user_id INTEGER NOT NULL DEFAULT 1,
    create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id)
);

CREATE TABLE IF NOT EXISTS flow_step (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    flow_id INTEGER NOT NULL,
    step_order INTEGER NOT NULL,
    type TEXT NOT NULL CHECK(type IN ('send', 'receive', 'delay', 'function')),
    name TEXT DEFAULT '',
    config TEXT DEFAULT '{}',
    FOREIGN KEY (flow_id) REFERENCES flow (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS flow_function (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT DEFAULT '',
    params TEXT DEFAULT '[]',
    script TEXT DEFAULT '',
    scope TEXT NOT NULL CHECK(scope IN ('global', 'flow')),
    flow_id INTEGER,
    user_id INTEGER NOT NULL DEFAULT 1,
    create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (flow_id) REFERENCES flow (id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users (id)
);

CREATE TABLE IF NOT EXISTS checklists (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    vendor TEXT DEFAULT '',
    model TEXT DEFAULT '',
    description TEXT DEFAULT '',
    user_id INTEGER NOT NULL DEFAULT 1,
    create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id)
);

CREATE TABLE IF NOT EXISTS checklist_engines (
    checklist_id INTEGER NOT NULL,
    engine_id INTEGER NOT NULL,
    PRIMARY KEY (checklist_id, engine_id),
    FOREIGN KEY (checklist_id) REFERENCES checklists (id) ON DELETE CASCADE,
    FOREIGN KEY (engine_id) REFERENCES engine (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS checklist_vids (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    checklist_id INTEGER NOT NULL,
    vid INTEGER NOT NULL,
    name TEXT NOT NULL,
    value TEXT DEFAULT '',
    format TEXT DEFAULT '',
    require INTEGER NOT NULL DEFAULT 0,
    description TEXT DEFAULT '',
    sort_order INTEGER DEFAULT 0,
    FOREIGN KEY (checklist_id) REFERENCES checklists (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS checklist_rptids (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    checklist_id INTEGER NOT NULL,
    rptid INTEGER NOT NULL,
    name TEXT NOT NULL,
    links TEXT DEFAULT '',
    require INTEGER NOT NULL DEFAULT 0,
    description TEXT DEFAULT '',
    sort_order INTEGER DEFAULT 0,
    FOREIGN KEY (checklist_id) REFERENCES checklists (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS checklist_ceids (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    checklist_id INTEGER NOT NULL,
    ceid INTEGER NOT NULL,
    name TEXT NOT NULL,
    links TEXT DEFAULT '',
    handler TEXT DEFAULT '',
    require INTEGER NOT NULL DEFAULT 0,
    description TEXT DEFAULT '',
    sort_order INTEGER DEFAULT 0,
    FOREIGN KEY (checklist_id) REFERENCES checklists (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS checklist_value_maps (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    checklist_id INTEGER NOT NULL,
    vid_name TEXT NOT NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    sort_order INTEGER DEFAULT 0,
    FOREIGN KEY (checklist_id) REFERENCES checklists (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS vendors (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    english_name TEXT DEFAULT '',
    full_name TEXT DEFAULT '',
    country TEXT DEFAULT '',
    website TEXT DEFAULT '',
    description TEXT DEFAULT '',
    user_id INTEGER NOT NULL DEFAULT 1,
    create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id)
);

CREATE TABLE IF NOT EXISTS equipment_models (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    vendor_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    category TEXT NOT NULL,
    description TEXT DEFAULT '',
    user_id INTEGER NOT NULL DEFAULT 1,
    create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    update_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (vendor_id) REFERENCES vendors (id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users (id),
    UNIQUE (vendor_id, name)
);
