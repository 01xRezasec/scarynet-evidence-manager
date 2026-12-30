package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestInitializeCreatesWorkspace(t *testing.T) {
	home := filepath.Join(t.TempDir(), "workspace")
	if err := Initialize(home); err != nil {
		t.Fatalf("Initialize() error = %v", err)
	}
	for _, path := range []string{
		filepath.Join(home, "sem.db"),
		filepath.Join(home, "evidence", "sha256"),
		filepath.Join(home, "staging"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected path %q: %v", path, err)
		}
	}
}

func TestDefaultHomeHonorsEnvironment(t *testing.T) {
	expected := filepath.Join(t.TempDir(), "custom-home")
	t.Setenv("SCARYNET_HOME", expected)
	got, err := DefaultHome()
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(expected)
	if err != nil {
		t.Fatal(err)
	}
	if got != abs {
		t.Fatalf("DefaultHome() = %q, want %q", got, abs)
	}
}

func createVersionOneDatabase(t *testing.T, home string) {
	t.Helper()
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(home, "sem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	statements := []string{
		"CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)",
		"CREATE TABLE cases (id TEXT PRIMARY KEY, title TEXT NOT NULL CHECK(length(trim(title)) > 0), notes TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'open' CHECK(status IN ('open','closed')))",
		"CREATE TABLE evidence (id TEXT PRIMARY KEY, case_id TEXT NOT NULL REFERENCES cases(id), original_name TEXT NOT NULL, sha256 TEXT NOT NULL, size_bytes INTEGER NOT NULL CHECK(size_bytes >= 0), stored_path TEXT NOT NULL UNIQUE, imported_at TEXT NOT NULL)",
		"CREATE INDEX idx_evidence_case_id ON evidence(case_id)",
		"CREATE INDEX idx_evidence_sha256 ON evidence(sha256)",
		"CREATE TABLE audit_events (sequence INTEGER PRIMARY KEY AUTOINCREMENT, event_id TEXT NOT NULL UNIQUE, event_type TEXT NOT NULL, subject_id TEXT NOT NULL, actor TEXT NOT NULL, occurred_at TEXT NOT NULL, previous_hash TEXT NOT NULL, event_hash TEXT NOT NULL UNIQUE)",
		"INSERT INTO schema_migrations(version, applied_at) VALUES(1, 'legacy-v1')",
		"INSERT INTO cases(id, title, notes, created_at, status) VALUES('case-1', 'Legacy case', 'preserve me', 'legacy-time', 'open')",
		"INSERT INTO evidence(id, case_id, original_name, sha256, size_bytes, stored_path, imported_at) VALUES('evidence-1', 'case-1', 'old.bin', 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa', 4, '/legacy/object', 'legacy-import-time')",
		"INSERT INTO audit_events(event_id, event_type, subject_id, actor, occurred_at, previous_hash, event_hash) VALUES('event-1', 'case.created', 'case-1', 'legacy-actor', 'legacy-event-time', '', 'legacy-hash')",
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("create version-1 database: %v; statement=%s", err, statement)
		}
	}
}

func createVersionThreeDatabase(t *testing.T, home string) {
	t.Helper()
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(home, "sem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	statements := []string{
		"CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)",
		"CREATE TABLE cases (id TEXT PRIMARY KEY, title TEXT NOT NULL CHECK(length(trim(title)) > 0), notes TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'open' CHECK(status IN ('open','closed')))",
		"CREATE TABLE evidence (id TEXT PRIMARY KEY, case_id TEXT NOT NULL REFERENCES cases(id), original_name TEXT NOT NULL, sha256 TEXT NOT NULL, size_bytes INTEGER NOT NULL CHECK(size_bytes >= 0), stored_path TEXT NOT NULL UNIQUE, imported_at TEXT NOT NULL)",
		"CREATE INDEX idx_evidence_case_id ON evidence(case_id)",
		"CREATE INDEX idx_evidence_sha256 ON evidence(sha256)",
		"CREATE TABLE audit_events (sequence INTEGER PRIMARY KEY AUTOINCREMENT, event_id TEXT NOT NULL UNIQUE, event_type TEXT NOT NULL, subject_id TEXT NOT NULL, actor TEXT NOT NULL, occurred_at TEXT NOT NULL, payload TEXT NOT NULL DEFAULT '', previous_hash TEXT NOT NULL, event_hash TEXT NOT NULL UNIQUE)",
		"CREATE TRIGGER audit_events_no_update BEFORE UPDATE ON audit_events BEGIN SELECT RAISE(ABORT, 'audit events are append-only'); END",
		"CREATE TRIGGER audit_events_no_delete BEFORE DELETE ON audit_events BEGIN SELECT RAISE(ABORT, 'audit events are append-only'); END",
		"INSERT INTO schema_migrations(version, applied_at) VALUES(1, 'legacy-v1'), (2, 'legacy-v2'), (3, 'legacy-v3')",
		"INSERT INTO cases(id, title, notes, created_at, status) VALUES('case-v3', 'Version three case', 'retain metadata', 'v3-time', 'open')",
		"INSERT INTO evidence(id, case_id, original_name, sha256, size_bytes, stored_path, imported_at) VALUES('evidence-v3', 'case-v3', 'v3.bin', 'cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc', 3, '/v3/object', 'v3-import')",
		"INSERT INTO audit_events(event_id, event_type, subject_id, actor, occurred_at, payload, previous_hash, event_hash) VALUES('event-v3', 'case.created', 'case-v3', 'v3-actor', 'v3-event-time', 'legacy-payload', '', 'v3-hash')",
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("create version-3 database: %v; statement=%s", err, statement)
		}
	}
}

func TestInitializeMigratesVersionThreeDatabase(t *testing.T) {
	home := filepath.Join(t.TempDir(), "version-three-workspace")
	createVersionThreeDatabase(t, home)

	if err := Initialize(home); err != nil {
		t.Fatalf("Initialize version-3 migration: %v", err)
	}
	db, err := Open(home)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var title, notes, payload string
	if err := db.QueryRow("SELECT title, notes FROM cases WHERE id='case-v3'").Scan(&title, &notes); err != nil {
		t.Fatal(err)
	}
	if title != "Version three case" || notes != "retain metadata" {
		t.Fatalf("version-3 case metadata changed: title=%q notes=%q", title, notes)
	}
	if err := db.QueryRow("SELECT payload FROM audit_events WHERE event_id='event-v3'").Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if payload != "legacy-payload" {
		t.Fatalf("version-3 audit payload changed: %q", payload)
	}
	if hasUnique, err := hasUniqueIndexOnColumn(db, "evidence", "stored_path"); err != nil {
		t.Fatal(err)
	} else if hasUnique {
		t.Fatal("version-3 stored_path uniqueness remains after migration")
	}
	var version int
	if err := db.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != latestSchemaVersion {
		t.Fatalf("schema version=%d, want %d", version, latestSchemaVersion)
	}
	if err := verifyForeignKeys(db); err != nil {
		t.Fatal(err)
	}
}

func TestInitializeMigratesRealVersionOneSchemaAndPreservesData(t *testing.T) {
	home := filepath.Join(t.TempDir(), "legacy-workspace")
	createVersionOneDatabase(t, home)

	if err := Initialize(home); err != nil {
		t.Fatalf("Initialize migration: %v", err)
	}

	db, err := Open(home)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var caseTitle, caseNotes, evidenceName, storedPath, importedAt string
	if err := db.QueryRow("SELECT title, notes FROM cases WHERE id='case-1'").Scan(&caseTitle, &caseNotes); err != nil {
		t.Fatal(err)
	}
	if caseTitle != "Legacy case" || caseNotes != "preserve me" {
		t.Fatalf("case data changed: title=%q notes=%q", caseTitle, caseNotes)
	}
	if err := db.QueryRow("SELECT original_name, stored_path, imported_at FROM evidence WHERE id='evidence-1'").Scan(&evidenceName, &storedPath, &importedAt); err != nil {
		t.Fatal(err)
	}
	if evidenceName != "old.bin" || storedPath != "/legacy/object" || importedAt != "legacy-import-time" {
		t.Fatalf("evidence data changed: name=%q path=%q imported=%q", evidenceName, storedPath, importedAt)
	}
	var payload string
	if err := db.QueryRow("SELECT payload FROM audit_events WHERE event_id='event-1'").Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if payload != "" {
		t.Fatalf("legacy audit payload=%q, want empty default", payload)
	}

	for _, idx := range []string{"idx_evidence_case_id", "idx_evidence_sha256"} {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?", idx).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("index %s missing after migration", idx)
		}
	}
	var version int
	if err := db.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != latestSchemaVersion {
		t.Fatalf("schema version=%d, want %d", version, latestSchemaVersion)
	}
	if err := verifyForeignKeys(db); err != nil {
		t.Fatal(err)
	}
	if hasUnique, err := hasUniqueIndexOnColumn(db, "evidence", "stored_path"); err != nil {
		t.Fatal(err)
	} else if hasUnique {
		t.Fatal("stored_path uniqueness remains after migration")
	}
	if _, err := db.Exec("INSERT INTO evidence(id,case_id,original_name,sha256,size_bytes,stored_path,imported_at) VALUES('evidence-2','case-1','duplicate.bin','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',4,'/legacy/object','now')"); err != nil {
		t.Fatalf("expected duplicate stored_path to be accepted: %v", err)
	}
	if _, err := db.Exec("UPDATE audit_events SET payload='changed' WHERE event_id='event-1'"); err == nil {
		t.Fatal("audit update was not blocked after migration")
	}
	if _, err := db.Exec("DELETE FROM audit_events WHERE event_id='event-1'"); err == nil {
		t.Fatal("audit delete was not blocked after migration")
	}
}

func TestInitializeMigrationIsIdempotent(t *testing.T) {
	home := filepath.Join(t.TempDir(), "workspace")
	if err := Initialize(home); err != nil {
		t.Fatal(err)
	}
	if err := Initialize(home); err != nil {
		t.Fatalf("second Initialize() failed: %v", err)
	}
	db, err := Open(home)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var version int
	if err := db.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != latestSchemaVersion {
		t.Fatalf("schema version=%d, want %d", version, latestSchemaVersion)
	}
}

func TestOpenEnforcesForeignKeys(t *testing.T) {
	home := filepath.Join(t.TempDir(), "workspace")
	if err := Initialize(home); err != nil {
		t.Fatal(err)
	}
	db, err := Open(home)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var enabled int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 {
		t.Fatalf("foreign_keys=%d, want 1", enabled)
	}
	if _, err := db.Exec("INSERT INTO evidence(id,case_id,original_name,sha256,size_bytes,stored_path,imported_at) VALUES('orphan','missing-case','x','hash',1,'/x','now')"); err == nil {
		t.Fatal("foreign-key violation was accepted")
	}
}

func TestInitializeRejectsFutureSchemaVersion(t *testing.T) {
	home := filepath.Join(t.TempDir(), "future-workspace")
	if err := Initialize(home); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(home, "sem.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO schema_migrations(version, applied_at) VALUES(99, 'future')"); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Initialize(home); err == nil {
		t.Fatal("Initialize accepted a database from a newer schema version")
	}
}

func TestFailedVersionFourMigrationRollsBackWithoutDroppingLegacyEvidence(t *testing.T) {
	home := filepath.Join(t.TempDir(), "broken-legacy-workspace")
	createVersionOneDatabase(t, home)

	// Simulate a legacy database containing an orphan row created while
	// foreign-key enforcement was disabled by an older/third-party client.
	db, err := sql.Open("sqlite", filepath.Join(home, "sem.db"))
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA foreign_keys=OFF"); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO evidence(id,case_id,original_name,sha256,size_bytes,stored_path,imported_at) VALUES('orphan','missing-case','orphan.bin','bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',1,'/orphan','legacy')"); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	if err := Initialize(home); err == nil {
		t.Fatal("Initialize accepted legacy foreign-key corruption")
	}

	check, err := sql.Open("sqlite", filepath.Join(home, "sem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	var count int
	if err := check.QueryRow("SELECT COUNT(*) FROM evidence WHERE id IN ('evidence-1','orphan')").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("legacy evidence rows after failed migration=%d, want 2", count)
	}
	hasUnique, err := hasUniqueIndexOnColumn(check, "evidence", "stored_path")
	if err != nil {
		t.Fatal(err)
	}
	if !hasUnique {
		t.Fatal("failed migration unexpectedly replaced the legacy evidence table")
	}
}

func TestInitializeRestrictsDatabaseFilePermissions(t *testing.T) {
	home := filepath.Join(t.TempDir(), "workspace")
	if err := Initialize(home); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(home, "sem.db"))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("database permissions=%#o, want 0600", info.Mode().Perm())
	}
}

func TestInitializeRestrictsExistingDatabaseFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses inherited ACLs rather than POSIX mode bits")
	}
	home := filepath.Join(t.TempDir(), "workspace")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(home, "sem.db")
	if err := os.WriteFile(dbPath, []byte(""), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dbPath, 0o666); err != nil {
		t.Fatal(err)
	}
	if err := Initialize(home); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("existing database permissions=%#o, want 0600", info.Mode().Perm())
	}
}

func TestInitializeRejectsSymlinkDatabasePath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated Windows privileges")
	}
	home := filepath.Join(t.TempDir(), "workspace")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "target.db")
	if err := os.WriteFile(target, []byte("do not modify"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(home, "sem.db")); err != nil {
		t.Fatal(err)
	}
	if err := Initialize(home); err == nil {
		t.Fatal("Initialize accepted a symlink database path")
	}
	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "do not modify" {
		t.Fatal("symlink target was modified")
	}
}

func TestOpenRestrictsExistingDatabaseFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses inherited ACLs rather than POSIX mode bits")
	}
	home := filepath.Join(t.TempDir(), "workspace")
	if err := Initialize(home); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(home, "sem.db")
	if err := os.Chmod(dbPath, 0o666); err != nil {
		t.Fatal(err)
	}
	db, err := Open(home)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	info, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("database permissions after Open()=%#o, want 0600", info.Mode().Perm())
	}
}

func TestInitializeCreatesPrivateWorkspaceDirectories(t *testing.T) {
	home := filepath.Join(t.TempDir(), "private-workspace")
	if err := Initialize(home); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows directory access is governed by ACLs, not POSIX mode bits")
	}
	for _, path := range []string{
		home,
		filepath.Join(home, "evidence"),
		filepath.Join(home, "evidence", "sha256"),
		filepath.Join(home, "staging"),
	} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s permissions=%#o; group/other access must be disabled", path, info.Mode().Perm())
		}
	}
}

func TestInitializeRejectsWorldAccessibleWorkspaceDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows directory access is governed by ACLs, not POSIX mode bits")
	}
	home := filepath.Join(t.TempDir(), "shared-workspace")
	if err := os.Mkdir(home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Initialize(home); err == nil {
		t.Fatal("Initialize accepted a group/world-accessible workspace directory")
	}
	info, err := os.Stat(home)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("Initialize unexpectedly changed existing directory permissions to %#o", info.Mode().Perm())
	}
}

func TestInitializeRejectsSymlinkWorkspaceDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated Windows privileges")
	}
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "workspace-link")
	if err := os.Symlink(target, home); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	if err := Initialize(home); err == nil {
		t.Fatal("Initialize accepted a symlink workspace directory")
	}
}

func TestOpenRejectsUninitializedWorkspace(t *testing.T) {
	home := filepath.Join(t.TempDir(), "uninitialized")
	if err := os.MkdirAll(home, 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := Open(home)
	if err == nil {
		if db != nil {
			db.Close()
		}
		t.Fatal("Open accepted an uninitialized workspace")
	}
}

func TestOpenRejectsFutureSchemaVersion(t *testing.T) {
	home := filepath.Join(t.TempDir(), "future-workspace")
	if err := Initialize(home); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(home, "sem.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO schema_migrations(version, applied_at) VALUES(99, 'future')"); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	opened, err := Open(home)
	if err == nil {
		if opened != nil {
			opened.Close()
		}
		t.Fatal("Open accepted a database from a newer schema version")
	}
}

func TestOpenRejectsMissingAuditImmutabilityTrigger(t *testing.T) {
	home := filepath.Join(t.TempDir(), "missing-trigger-workspace")
	if err := Initialize(home); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(home, "sem.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DROP TRIGGER audit_events_no_update"); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	opened, err := Open(home)
	if err == nil {
		if opened != nil {
			opened.Close()
		}
		t.Fatal("Open accepted a workspace missing an audit immutability trigger")
	}
}


func TestInitializeRejectsSymlinkAncestorDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated Windows privileges")
	}
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "workspace-parent")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	workspace := filepath.Join(link, "nested", "workspace")
	if err := Initialize(workspace); err == nil {
		t.Fatal("Initialize followed a symlink in a workspace ancestor")
	}
	if _, err := os.Stat(filepath.Join(target, "nested")); !os.IsNotExist(err) {
		t.Fatalf("Initialize created content through symlink ancestor; stat err=%v", err)
	}
}
