package database

const TableSchema = `
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS properties (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    address TEXT UNIQUE NOT NULL,
    state TEXT,
    annual_take_home REAL,
    total_tax_rate TEXT,
    suggested_max_mortgage REAL,
    estimated_value_5yr REAL,
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
);`
