package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const schema = `
PRAGMA foreign_keys = ON;
CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY,
    applied_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS cases (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL CHECK(length(trim(title)) > 0),
    notes TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'open' CHECK(status IN ('open', 'closed'))
);
CREATE TABLE IF NOT EXISTS evidence (
    id TEXT PRIMARY KEY,
    case_id TEXT NOT NULL REFERENCES cases(id),
    original_name TEXT NOT NULL,
    sha256 TEXT NOT NULL,
    size_bytes INTEGER NOT NULL CHECK(size_bytes >= 0),
    stored_path TEXT NOT NULL,
    imported_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_evidence_case_id ON evidence(case_id);
CREATE INDEX IF NOT EXISTS idx_evidence_sha256 ON evidence(sha256);
CREATE TABLE IF NOT EXISTS audit_events (
    sequence INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id TEXT NOT NULL UNIQUE,
    event_type TEXT NOT NULL,
    subject_id TEXT NOT NULL,
    actor TEXT NOT NULL,
    occurred_at TEXT NOT NULL,
    payload TEXT NOT NULL DEFAULT '',
    previous_hash TEXT NOT NULL,
    event_hash TEXT NOT NULL UNIQUE
);
`

func DefaultHome() (string, error) {
	if configured := os.Getenv("SCARYNET_HOME"); configured != "" {
		return filepath.Abs(configured)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config directory: %w", err)
	}
	return filepath.Join(base, "scarynet", "evidence-manager"), nil
}

func Initialize(home string) error {
	abs, err := filepath.Abs(home)
	if err != nil {
		return fmt.Errorf("resolve workspace path: %w", err)
	}
	for _, dir := range []string{abs, filepath.Join(abs, "evidence", "sha256"), filepath.Join(abs, "staging")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("create workspace directory %q: %w", dir, err)
		}
	}
	db, err := sql.Open("sqlite", filepath.Join(abs, "sem.db"))
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("initialize database schema: %w", err)
	}
	// Upgrade databases created by the initial foundation schema.
	rows, err := db.Query("PRAGMA table_info(audit_events)")
	if err != nil {
		return fmt.Errorf("inspect audit schema: %w", err)
	}
	hasPayload := false
	for rows.Next() {
		var cid, notnull, pk int
		var name, dataType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &dataType, &notnull, &defaultValue, &pk); err != nil {
			rows.Close()
			return fmt.Errorf("read audit schema: %w", err)
		}
		if name == "payload" {
			hasPayload = true
		}
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close audit schema inspection: %w", err)
	}
	if !hasPayload {
		if _, err := db.Exec("ALTER TABLE audit_events ADD COLUMN payload TEXT NOT NULL DEFAULT ''"); err != nil {
			return fmt.Errorf("upgrade audit schema: %w", err)
		}
	}
	if _, err := db.Exec("INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES(1, datetime('now'))"); err != nil {
		return fmt.Errorf("record schema migration: %w", err)
	}
	if _, err := db.Exec("INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES(2, datetime('now'))"); err != nil {
		return fmt.Errorf("record schema migration: %w", err)
	}

	// Migration 3: prevent accidental mutation of the local audit history.
	// These triggers are defense-in-depth, not protection against a host
	// administrator who can alter the database schema or replace the DB file.
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin audit immutability migration: %w", err)
	}
	defer tx.Rollback()
	for _, statement := range []string{
		`CREATE TRIGGER IF NOT EXISTS audit_events_no_update
			BEFORE UPDATE ON audit_events
			BEGIN SELECT RAISE(ABORT, 'audit events are append-only'); END`,
		`CREATE TRIGGER IF NOT EXISTS audit_events_no_delete
			BEFORE DELETE ON audit_events
			BEGIN SELECT RAISE(ABORT, 'audit events are append-only'); END`,
	} {
		if _, err := tx.Exec(statement); err != nil {
			return fmt.Errorf("create audit immutability trigger: %w", err)
		}
	}
	if _, err := tx.Exec("INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES(3, datetime('now'))"); err != nil {
		return fmt.Errorf("record schema migration 3: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit audit immutability migration: %w", err)
	}

	// Migration 4: allow multiple evidence records to reference the same
	// content-addressed object. The object is shared; evidence records remain
	// distinct so case, filename, and custody context are preserved.
	migrationTx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin shared evidence object migration: %w", err)
	}
	var migration4 int
	if err := migrationTx.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version=4").Scan(&migration4); err != nil {
		migrationTx.Rollback()
		return fmt.Errorf("check schema migration 4: %w", err)
	}
	if migration4 == 0 {
		for _, statement := range []string{
			`CREATE TABLE evidence_v4 (
				id TEXT PRIMARY KEY,
				case_id TEXT NOT NULL REFERENCES cases(id),
				original_name TEXT NOT NULL,
				sha256 TEXT NOT NULL,
				size_bytes INTEGER NOT NULL CHECK(size_bytes >= 0),
				stored_path TEXT NOT NULL,
				imported_at TEXT NOT NULL
			)`,
			"INSERT INTO evidence_v4(id,case_id,original_name,sha256,size_bytes,stored_path,imported_at) SELECT id,case_id,original_name,sha256,size_bytes,stored_path,imported_at FROM evidence",
			"DROP TABLE evidence",
			"ALTER TABLE evidence_v4 RENAME TO evidence",
			"CREATE INDEX idx_evidence_case_id ON evidence(case_id)",
			"CREATE INDEX idx_evidence_sha256 ON evidence(sha256)",
			"INSERT INTO schema_migrations(version, applied_at) VALUES(4, datetime('now'))",
		} {
			if _, err := migrationTx.Exec(statement); err != nil {
				migrationTx.Rollback()
				return fmt.Errorf("apply schema migration 4: %w", err)
			}
		}
	}
	if err := migrationTx.Commit(); err != nil {
		return fmt.Errorf("commit shared evidence object migration: %w", err)
	}
	return nil
}

func Open(home string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath.Join(home, "sem.db"))
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}
	return db, nil
}
