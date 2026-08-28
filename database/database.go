package database

import (
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite" // pure-Go SQLite driver, registered via side-effect import
)

// ErrNotFound is returned by lookup functions across this package when
// a query legitimately finds no row (as opposed to a real DB error).
var ErrNotFound = errors.New("not found")

// DB is the shared, package-level connection pool used by the whole
// app. A *sql.DB is not "one connection" — it's a pool that manages
// many underlying connections safely for concurrent use, so we open it
// once at startup and reuse it everywhere instead of opening a new
// connection per request.
var DB *sql.DB

// Init opens the SQLite file at path, verifies the connection works,
// turns on foreign key enforcement, and makes sure all tables exist.
// Call this once, early in main().
func Init(path string) error {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}

	// sql.Open only validates its arguments — it doesn't actually talk
	// to the database yet. Ping forces a real connection now, so a bad
	// path or permissions problem fails loudly at startup instead of
	// silently on the first request.
	if err := db.Ping(); err != nil {
		return fmt.Errorf("pinging database: %w", err)
	}

	// SQLite ships with foreign key ENFORCEMENT off by default, even
	// though the schema below declares FOREIGN KEY constraints. Without
	// this pragma, deleting a user would silently leave orphaned tasks
	// and sessions behind instead of being blocked or cascaded.
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		return fmt.Errorf("enabling foreign keys: %w", err)
	}

	DB = db
	return createTables()
}

// createTables runs CREATE TABLE IF NOT EXISTS for every table. Note
// the "IF NOT EXISTS": this only creates tables that don't exist yet —
// it does NOT alter an existing table's columns. If you already have a
// taskflow.db from before the users table gained first_name/last_name/
// email/date_of_birth, delete that file (or add a proper migration)
// rather than expecting this to patch it in place.
func createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		username      TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		first_name    TEXT NOT NULL,
		last_name     TEXT NOT NULL,
		email         TEXT NOT NULL UNIQUE,
		date_of_birth TEXT NOT NULL,
		created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS tasks (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id     INTEGER NOT NULL,
		title       TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		status      TEXT NOT NULL DEFAULT 'pending',
		priority    TEXT NOT NULL DEFAULT 'medium',
		created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS sessions (
		id         TEXT PRIMARY KEY,
		user_id    INTEGER NOT NULL,
		expires_at DATETIME NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	`

	if _, err := DB.Exec(schema); err != nil {
		return fmt.Errorf("creating tables: %w", err)
	}
	return nil
}

// Close releases the connection pool. Deferred once from main() on
// shutdown.
func Close() error {
	if DB == nil {
		return nil
	}
	return DB.Close()
}
