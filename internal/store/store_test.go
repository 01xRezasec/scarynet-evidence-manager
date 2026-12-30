package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestInitializeCreatesWorkspace(t *testing.T) {
	home := filepath.Join(t.TempDir(), "workspace")
	if err := Initialize(home); err != nil { t.Fatalf("Initialize() error = %v", err) }
	for _, path := range []string{filepath.Join(home, "sem.db"), filepath.Join(home, "evidence", "sha256"), filepath.Join(home, "staging")} {
		if _, err := os.Stat(path); err != nil { t.Errorf("expected path %q: %v", path, err) }
	}
}

func TestDefaultHomeHonorsEnvironment(t *testing.T) {
	expected := filepath.Join(t.TempDir(), "custom-home")
	t.Setenv("SCARYNET_HOME", expected)
	got, err := DefaultHome()
	if err != nil { t.Fatal(err) }
	abs, err := filepath.Abs(expected)
	if err != nil { t.Fatal(err) }
	if got != abs { t.Fatalf("DefaultHome() = %q, want %q", got, abs) }
}

func TestInitializeMigratesUniqueStoredPathAndPreservesRows(t *testing.T) {
 home:=filepath.Join(t.TempDir(),"legacy-workspace")
 if err:=os.MkdirAll(home,0o700); err!=nil {t.Fatal(err)}
 db,err:=sql.Open("sqlite",filepath.Join(home,"sem.db")); if err!=nil {t.Fatal(err)}
 statements:=[]string{
  "CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)",
  "CREATE TABLE cases (id TEXT PRIMARY KEY, title TEXT NOT NULL, notes TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'open')",
  "CREATE TABLE evidence (id TEXT PRIMARY KEY, case_id TEXT NOT NULL REFERENCES cases(id), original_name TEXT NOT NULL, sha256 TEXT NOT NULL, size_bytes INTEGER NOT NULL, stored_path TEXT NOT NULL UNIQUE, imported_at TEXT NOT NULL)",
  "INSERT INTO schema_migrations(version,applied_at) VALUES(1,'legacy'),(2,'legacy'),(3,'legacy')",
  "INSERT INTO cases(id,title,notes,created_at,status) VALUES('case-1','Legacy case','','legacy','open')",
  "INSERT INTO evidence(id,case_id,original_name,sha256,size_bytes,stored_path,imported_at) VALUES('evidence-1','case-1','old.bin','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',4,'/legacy/object','legacy')",
 }
 for _,q:=range statements {if _,err:=db.Exec(q); err!=nil {db.Close(); t.Fatalf("create legacy schema: %v",err)}}
 if err:=db.Close(); err!=nil {t.Fatal(err)}
 if err:=Initialize(home); err!=nil {t.Fatalf("Initialize migration: %v",err)}
 migrated,err:=sql.Open("sqlite",filepath.Join(home,"sem.db")); if err!=nil {t.Fatal(err)}; defer migrated.Close()
 var count int
 if err:=migrated.QueryRow("SELECT COUNT(*) FROM evidence").Scan(&count); err!=nil {t.Fatal(err)}
 if count!=1 {t.Fatalf("legacy rows=%d, want 1",count)}
 if _,err:=migrated.Exec("INSERT INTO evidence(id,case_id,original_name,sha256,size_bytes,stored_path,imported_at) VALUES('evidence-2','case-1','duplicate.bin','aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',4,'/legacy/object','now')"); err!=nil {t.Fatalf("stored_path uniqueness remains: %v",err)}
 for _,idx:=range []string{"idx_evidence_case_id","idx_evidence_sha256"} {var n int; if err:=migrated.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?",idx).Scan(&n); err!=nil {t.Fatal(err)}; if n!=1 {t.Fatalf("index %s missing",idx)}}
 var version int
 if err:=migrated.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&version); err!=nil {t.Fatal(err)}
 if version!=4 {t.Fatalf("schema version=%d, want 4",version)}
}
