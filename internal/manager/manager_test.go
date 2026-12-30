package manager

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/01xRezasec/scarynet-evidence-manager/internal/store"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	home:=filepath.Join(t.TempDir(),"workspace")
	if err:=store.Initialize(home);err!=nil {t.Fatal(err)}
	m,err:=Open(home);if err!=nil {t.Fatal(err)}
	t.Cleanup(func(){_ = m.Close()})
	return m
}

func TestCreateCaseAndAuditChain(t *testing.T) {
	m:=newTestManager(t)
	c,err:=m.CreateCase("Engagement Alpha","authorized test")
	if err!=nil {t.Fatal(err)}
	if c.ID=="" || c.Status!="open" {t.Fatalf("unexpected case: %#v",c)}
	cases,err:=m.ListCases()
	if err!=nil {t.Fatal(err)}
	if len(cases)!=1 || cases[0].ID!=c.ID {t.Fatalf("unexpected cases: %#v",cases)}
	n,err:=m.VerifyAudit()
	if err!=nil {t.Fatal(err)}
	if n!=1 {t.Fatalf("audit events=%d, want 1",n)}
}

func TestImportAndVerifyEvidence(t *testing.T) {
	m:=newTestManager(t)
	c,err:=m.CreateCase("Evidence test","")
	if err!=nil {t.Fatal(err)}
	source:=filepath.Join(t.TempDir(),"sample.txt")
	if err:=os.WriteFile(source,[]byte("evidence sample"),0o600);err!=nil {t.Fatal(err)}
	e,err:=m.ImportEvidence(c.ID,source)
	if err!=nil {t.Fatal(err)}
	if e.SHA256=="" || e.SizeBytes!=15 {t.Fatalf("unexpected evidence: %#v",e)}
	_,ok,err:=m.VerifyEvidence(e.ID)
	if err!=nil || !ok {t.Fatalf("verify failed: ok=%v err=%v",ok,err)}
	if err:=os.WriteFile(e.StoredPath,[]byte("tampered"),0o600);err!=nil {t.Fatal(err)}
	_,ok,err=m.VerifyEvidence(e.ID)
	if err!=nil {t.Fatal(err)}
	if ok {t.Fatal("tampered evidence unexpectedly passed verification")}
	if _,err:=m.VerifyAudit();err!=nil {t.Fatal(err)}
}

func TestImportRejectsSymlink(t *testing.T) {
	m:=newTestManager(t)
	c,err:=m.CreateCase("Symlink test","")
	if err!=nil {t.Fatal(err)}
	target:=filepath.Join(t.TempDir(),"target")
	if err:=os.WriteFile(target,[]byte("secret"),0o600);err!=nil {t.Fatal(err)}
	link:=filepath.Join(t.TempDir(),"link")
	if err:=os.Symlink(target,link);err!=nil {t.Skipf("symlinks unavailable: %v",err)}
	if _,err:=m.ImportEvidence(c.ID,link);err==nil {t.Fatal("expected symlink rejection")}
}

func TestImportRejectsClosedOrUnknownCase(t *testing.T) {
	m:=newTestManager(t)
	source:=filepath.Join(t.TempDir(),"file")
	if err:=os.WriteFile(source,[]byte("x"),0o600);err!=nil {t.Fatal(err)}
	if _,err:=m.ImportEvidence("missing",source);err==nil {t.Fatal("expected unknown case rejection")}
}
 
func TestRecordCustodyExtendsAuditChain(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Custody test", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "evidence.bin")
	if err := os.WriteFile(source, []byte("custody evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.RecordCustody(e.ID, "transferred", "Handed to incident response analyst"); err != nil {
		t.Fatal(err)
	}
	count, err := m.VerifyAudit()
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("audit event count = %d, want 3", count)
	}
}


func TestAuditEventsCannotBeUpdatedOrDeleted(t *testing.T) {
	m := newTestManager(t)
	if _, err := m.CreateCase("Immutable audit test", ""); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		"UPDATE audit_events SET payload = 'rewritten' WHERE sequence = 1",
		"DELETE FROM audit_events WHERE sequence = 1",
	} {
		if _, err := m.DB.Exec(query); err == nil {
			t.Fatalf("expected audit mutation to be rejected: %s", query)
		}
	}
	if count, err := m.VerifyAudit(); err != nil || count != 1 {
		t.Fatalf("audit verification after rejected mutation: count=%d err=%v", count, err)
	}
}
