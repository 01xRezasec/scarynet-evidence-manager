package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	_ "modernc.org/sqlite"
)

const latestSchemaVersion = 4

// bootstrapSchema is the original version-1 schema. New workspaces are created
// at this baseline and then upgraded through the same migrations as old ones.
const bootstrapSchema = `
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
    stored_path TEXT NOT NULL UNIQUE,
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
	for _, dir := range []string{
		abs,
		filepath.Join(abs, "evidence"),
		filepath.Join(abs, "evidence", "sha256"),
		filepath.Join(abs, "staging"),
	} {
		if err := ensurePrivateDirectory(dir); err != nil {
			return fmt.Errorf("secure workspace directory %q: %w", dir, err)
		}
	}

	dbPath := filepath.Join(abs, "sem.db")
	if err := prepareDatabaseFile(dbPath); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	// SQLite foreign_keys is connection-local. Pin database/sql to one
	// connection before setting it and running any schema or migration work.
	db.SetMaxOpenConns(1)
	if err := enableForeignKeys(db); err != nil {
		return err
	}

	// Refuse a database created by a newer SEM before creating or changing
	// any objects in it.
	migrationsTable, err := tableExists(db, "schema_migrations")
	if err != nil {
		return err
	}
	if migrationsTable {
		version, err := currentSchemaVersion(db)
		if err != nil {
			return err
		}
		if version > latestSchemaVersion {
			return fmt.Errorf("database schema version %d is newer than supported version %d", version, latestSchemaVersion)
		}
	}

	bootstrapTx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin baseline schema initialization: %w", err)
	}
	if _, err := bootstrapTx.Exec(bootstrapSchema); err != nil {
		bootstrapTx.Rollback()
		return fmt.Errorf("initialize baseline database schema: %w", err)
	}
	if _, err := bootstrapTx.Exec("INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES(1, datetime('now'))"); err != nil {
		bootstrapTx.Rollback()
		return fmt.Errorf("record schema migration 1: %w", err)
	}
	if err := bootstrapTx.Commit(); err != nil {
		return fmt.Errorf("commit baseline schema initialization: %w", err)
	}

	version, err := currentSchemaVersion(db)
	if err != nil {
		return err
	}
	if version > latestSchemaVersion {
		return fmt.Errorf("database schema version %d is newer than supported version %d", version, latestSchemaVersion)
	}

	if err := migrateAuditPayload(db); err != nil {
		return err
	}
	if err := migrateAppendOnlyAudit(db); err != nil {
		return err
	}
	if err := migrateSharedEvidenceObjects(db); err != nil {
		return err
	}
	if err := verifyForeignKeys(db); err != nil {
		return err
	}
	if err := verifyFinalSchema(db); err != nil {
		return err
	}
	return nil
}

func enableForeignKeys(db *sql.DB) error {
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return fmt.Errorf("enable SQLite foreign keys: %w", err)
	}
	var enabled int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&enabled); err != nil {
		return fmt.Errorf("verify SQLite foreign-key setting: %w", err)
	}
	if enabled != 1 {
		return fmt.Errorf("SQLite foreign-key enforcement is disabled")
	}
	return nil
}

func tableExists(db *sql.DB, table string) (bool, error) {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count); err != nil {
		return false, fmt.Errorf("inspect database table %q: %w", table, err)
	}
	return count == 1, nil
}

func currentSchemaVersion(db *sql.DB) (int, error) {
	var version sql.NullInt64
	if err := db.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil {
		return 0, fmt.Errorf("read schema version: %w", err)
	}
	if !version.Valid {
		return 0, nil
	}
	return int(version.Int64), nil
}

func tableHasColumn(db *sql.DB, table, column string) (bool, error) {
	// Table names are fixed internal identifiers, not user input.
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false, fmt.Errorf("inspect %s table: %w", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, dataType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			return false, fmt.Errorf("read %s table metadata: %w", table, err)
		}
		if name == column {
			return true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("iterate %s table metadata: %w", table, err)
	}
	return false, nil
}

func migrateAuditPayload(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin audit payload migration: %w", err)
	}
	defer tx.Rollback()

	hasPayload, err := tableHasColumnTx(tx, "audit_events", "payload")
	if err != nil {
		return err
	}
	if !hasPayload {
		if _, err := tx.Exec("ALTER TABLE audit_events ADD COLUMN payload TEXT NOT NULL DEFAULT ''"); err != nil {
			return fmt.Errorf("add audit payload column: %w", err)
		}
	}
	if _, err := tx.Exec("INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES(2, datetime('now'))"); err != nil {
		return fmt.Errorf("record schema migration 2: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit audit payload migration: %w", err)
	}
	return nil
}

func tableHasColumnTx(tx *sql.Tx, table, column string) (bool, error) {
	rows, err := tx.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false, fmt.Errorf("inspect %s table: %w", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, dataType string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			return false, fmt.Errorf("read %s table metadata: %w", table, err)
		}
		if name == column {
			return true, nil
		}
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("iterate %s table metadata: %w", table, err)
	}
	return false, nil
}

func migrateAppendOnlyAudit(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin append-only audit migration: %w", err)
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
		return fmt.Errorf("commit append-only audit migration: %w", err)
	}
	return nil
}

func hasUniqueIndexOnColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query("PRAGMA index_list(" + table + ")")
	if err != nil {
		return false, fmt.Errorf("inspect %s indexes: %w", table, err)
	}
	type index struct {
		name string
	}
	var indexes []index
	for rows.Next() {
		var seq, unique, partial int
		var name, origin string
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			rows.Close()
			return false, fmt.Errorf("read %s index metadata: %w", table, err)
		}
		if unique == 1 {
			indexes = append(indexes, index{name: name})
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return false, fmt.Errorf("iterate %s indexes: %w", table, err)
	}
	if err := rows.Close(); err != nil {
		return false, fmt.Errorf("close %s index inspection: %w", table, err)
	}

	for _, idx := range indexes {
		quoted := "\"" + strings.ReplaceAll(idx.name, "\"", "\"\"") + "\""
		columns, err := db.Query("PRAGMA index_info(" + quoted + ")")
		if err != nil {
			return false, fmt.Errorf("inspect unique index %q: %w", idx.name, err)
		}
		var names []string
		for columns.Next() {
			var seq, cid int
			var name sql.NullString
			if err := columns.Scan(&seq, &cid, &name); err != nil {
				columns.Close()
				return false, fmt.Errorf("read unique index %q: %w", idx.name, err)
			}
			if name.Valid {
				names = append(names, name.String)
			}
		}
		if err := columns.Err(); err != nil {
			columns.Close()
			return false, fmt.Errorf("iterate unique index %q: %w", idx.name, err)
		}
		if err := columns.Close(); err != nil {
			return false, fmt.Errorf("close unique index %q: %w", idx.name, err)
		}
		if len(names) == 1 && names[0] == column {
			return true, nil
		}
	}
	return false, nil
}

func migrateSharedEvidenceObjects(db *sql.DB) error {
	version, err := currentSchemaVersion(db)
	if err != nil {
		return err
	}
	hasUniquePath, err := hasUniqueIndexOnColumn(db, "evidence", "stored_path")
	if err != nil {
		return err
	}
	if version >= 4 && !hasUniquePath {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin shared evidence object migration: %w", err)
	}
	defer tx.Rollback()

	if hasUniquePath {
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
		} {
			if _, err := tx.Exec(statement); err != nil {
				return fmt.Errorf("apply schema migration 4: %w", err)
			}
		}
	}
	if _, err := tx.Exec("INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES(4, datetime('now'))"); err != nil {
		return fmt.Errorf("record schema migration 4: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit shared evidence object migration: %w", err)
	}
	return nil
}

func verifyForeignKeys(db *sql.DB) error {
	rows, err := db.Query("PRAGMA foreign_key_check")
	if err != nil {
		return fmt.Errorf("check database foreign keys: %w", err)
	}
	defer rows.Close()
	if rows.Next() {
		var table string
		var rowID sql.NullInt64
		var parent string
		var foreignKeyID int
		if err := rows.Scan(&table, &rowID, &parent, &foreignKeyID); err != nil {
			return fmt.Errorf("read foreign-key violation: %w", err)
		}
		return fmt.Errorf("database contains a foreign-key violation in table %q (parent %q, constraint %d)", table, parent, foreignKeyID)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate foreign-key check: %w", err)
	}
	return nil
}

func verifyFinalSchema(db *sql.DB) error {
	hasPayload, err := tableHasColumn(db, "audit_events", "payload")
	if err != nil {
		return err
	}
	if !hasPayload {
		return fmt.Errorf("database schema validation failed: audit_events.payload is missing")
	}
	hasUniquePath, err := hasUniqueIndexOnColumn(db, "evidence", "stored_path")
	if err != nil {
		return err
	}
	if hasUniquePath {
		return fmt.Errorf("database schema validation failed: evidence.stored_path is still unique")
	}
	for _, trigger := range []string{"audit_events_no_update", "audit_events_no_delete"} {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='trigger' AND name=?", trigger).Scan(&count); err != nil {
			return fmt.Errorf("inspect required audit trigger %q: %w", trigger, err)
		}
		if count != 1 {
			return fmt.Errorf("database schema validation failed: required audit trigger %q is missing", trigger)
		}
	}
	version, err := currentSchemaVersion(db)
	if err != nil {
		return err
	}
	if version != latestSchemaVersion {
		return fmt.Errorf("database schema validation failed: version=%d, want %d", version, latestSchemaVersion)
	}
	return nil
}

// ensurePrivateDirectory creates a SEM-managed directory when absent and
// rejects symlinks, non-directories, and group/world-accessible POSIX modes.
// Existing directories are never chmod'ed implicitly: custom workspace
// permissions must be reviewed and corrected by the operator.
// rejectSymlinkAncestors checks every existing path component before
// MkdirAll can follow an ancestor symlink. It is a defense-in-depth check;
// callers must still protect the workspace from concurrent hostile mutation.
func rejectSymlinkAncestors(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve directory path: %w", err)
	}
	volume := filepath.VolumeName(abs)
	root := volume + string(os.PathSeparator)
	relative := strings.TrimPrefix(abs, root)
	current := root
	for _, component := range strings.Split(relative, string(os.PathSeparator)) {
		if component == "" || component == "." {
			continue
		}
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("inspect path component %q: %w", current, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("path component %q is a symlink", current)
		}
		if !info.IsDir() {
			return fmt.Errorf("path component %q is not a directory", current)
		}
	}
	return nil
}

func ensurePrivateDirectory(path string) error {
	if err := rejectSymlinkAncestors(path); err != nil {
		return err
	}
	if err := os.MkdirAll(path, 0o700); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	// Recheck after creation so a changed final path is not accepted.
	if err := rejectSymlinkAncestors(path); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("inspect directory: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return fmt.Errorf("path must be a real directory, not a symlink or special file")
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("directory permissions are %#o; group and other access must be disabled (expected 0700)", info.Mode().Perm())
	}
	return nil
}

// prepareDatabaseFile ensures the database path is a regular file and applies
// owner-only POSIX permissions. Windows permissions are governed by inherited
// ACLs; changing them safely requires Windows-specific ACL management.
func prepareDatabaseFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect database file: %w", err)
	}
	if err == nil && (info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular()) {
		return fmt.Errorf("database path %q must be a regular file, not a symlink or special file", path)
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("create or open database file: %w", err)
	}
	defer file.Close()

	openedInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("inspect opened database file: %w", err)
	}
	pathInfo, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("recheck database path: %w", err)
	}
	if pathInfo.Mode()&os.ModeSymlink != 0 || !pathInfo.Mode().IsRegular() || !os.SameFile(openedInfo, pathInfo) {
		return fmt.Errorf("database path changed while opening; refusing unsafe file")
	}

	if runtime.GOOS != "windows" {
		if err := file.Chmod(0o600); err != nil {
			return fmt.Errorf("restrict database file permissions to owner read/write: %w", err)
		}
	}
	return nil
}

func Open(home string) (*sql.DB, error) {
	for _, dir := range []string{
		home,
		filepath.Join(home, "evidence"),
		filepath.Join(home, "evidence", "sha256"),
		filepath.Join(home, "staging"),
	} {
		if err := ensurePrivateDirectory(dir); err != nil {
			return nil, fmt.Errorf("secure workspace directory %q: %w", dir, err)
		}
	}
	dbPath := filepath.Join(home, "sem.db")
	if err := prepareDatabaseFile(dbPath); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if err := enableForeignKeys(db); err != nil {
		db.Close()
		return nil, err
	}
	migrationsTable, err := tableExists(db, "schema_migrations")
	if err != nil {
		db.Close()
		return nil, err
	}
	if !migrationsTable {
		db.Close()
		return nil, fmt.Errorf("workspace is not initialized; run sem init first")
	}
	version, err := currentSchemaVersion(db)
	if err != nil {
		db.Close()
		return nil, err
	}
	if version > latestSchemaVersion {
		db.Close()
		return nil, fmt.Errorf("database schema version %d is newer than supported version %d", version, latestSchemaVersion)
	}
	if version != latestSchemaVersion {
		db.Close()
		return nil, fmt.Errorf("database schema version %d requires initialization or migration; run sem init", version)
	}
	if err := verifyForeignKeys(db); err != nil {
		db.Close()
		return nil, err
	}
	if err := verifyFinalSchema(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
