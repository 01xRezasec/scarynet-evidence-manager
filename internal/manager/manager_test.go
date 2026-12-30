package manager

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/01xRezasec/scarynet-evidence-manager/internal/store"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	home := filepath.Join(t.TempDir(), "workspace")
	if err := store.Initialize(home); err != nil {
		t.Fatal(err)
	}
	m, err := Open(home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close() })
	return m
}

func TestCreateCaseAndAuditChain(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Engagement Alpha", "authorized test")
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == "" || c.Status != "open" {
		t.Fatalf("unexpected case: %#v", c)
	}
	cases, err := m.ListCases()
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 1 || cases[0].ID != c.ID {
		t.Fatalf("unexpected cases: %#v", cases)
	}
	n, err := m.VerifyAudit()
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("audit events=%d, want 1", n)
	}
}

func TestImportAndVerifyEvidence(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Evidence test", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(source, []byte("evidence sample"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	if e.SHA256 == "" || e.SizeBytes != 15 {
		t.Fatalf("unexpected evidence: %#v", e)
	}
	_, ok, err := m.VerifyEvidence(e.ID)
	if err != nil || !ok {
		t.Fatalf("verify failed: ok=%v err=%v", ok, err)
	}
	if err := os.WriteFile(e.StoredPath, []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, ok, err = m.VerifyEvidence(e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("tampered evidence unexpectedly passed verification")
	}
	if _, err := m.VerifyAudit(); err != nil {
		t.Fatal(err)
	}
}

func TestImportRejectsSymlink(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Symlink test", "")
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := m.ImportEvidence(c.ID, link); err == nil {
		t.Fatal("expected symlink rejection")
	}
}

func TestImportRejectsClosedOrUnknownCase(t *testing.T) {
	m := newTestManager(t)
	source := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(source, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ImportEvidence("missing", source); err == nil {
		t.Fatal("expected unknown case rejection")
	}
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

func TestCheckStorageFindsOrphanWithoutDeletingIt(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Storage reconciliation", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "evidence.bin")
	if err := os.WriteFile(source, []byte("retained evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	orphanData := []byte("orphaned but valid object")
	orphanHash := sha256.Sum256(orphanData)
	orphanName := hex.EncodeToString(orphanHash[:])
	orphanPath := filepath.Join(m.Home, "evidence", "sha256", orphanName)
	if err := os.WriteFile(orphanPath, orphanData, 0o600); err != nil {
		t.Fatal(err)
	}
	stagingPath := filepath.Join(m.Home, "staging", "interrupted.part")
	if err := os.WriteFile(stagingPath, []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}

	report, err := m.CheckStorage()
	if err != nil {
		t.Fatal(err)
	}
	if report.ReferencedObjects != 1 || report.VerifiedObjects != 1 {
		t.Fatalf("unexpected object counts: %#v", report)
	}
	if len(report.OrphanedObjects) != 1 || report.OrphanedObjects[0] != orphanName {
		t.Fatalf("orphan not detected: %#v", report.OrphanedObjects)
	}
	if len(report.StagingFiles) != 1 || report.StagingFiles[0] != "interrupted.part" {
		t.Fatalf("staging file not reported: %#v", report.StagingFiles)
	}
	if _, err := os.Stat(orphanPath); err != nil {
		t.Fatalf("orphan was modified or removed: %v", err)
	}
	if _, ok, err := m.VerifyEvidence(e.ID); err != nil || !ok {
		t.Fatalf("referenced evidence changed: ok=%v err=%v", ok, err)
	}
}

func TestCheckStorageDetectsDatabaseSizeMismatch(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Storage metadata size mismatch", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "evidence.bin")
	content := []byte("size metadata integrity")
	if err := os.WriteFile(source, content, 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.DB.Exec("UPDATE evidence SET size_bytes=size_bytes+1 WHERE id=?", e.ID); err != nil {
		t.Fatal(err)
	}
	report, err := m.CheckStorage()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.CorruptObjects) != 1 || report.CorruptObjects[0] != e.SHA256+" (database size mismatch)" {
		t.Fatalf("database size mismatch not reported: %#v", report.CorruptObjects)
	}
	if _, ok, err := m.VerifyEvidence(e.ID); err != nil || ok {
		t.Fatalf("VerifyEvidence accepted inconsistent metadata: ok=%v err=%v", ok, err)
	}
}

func TestCheckStorageDetectsMissingAndCorruptObjects(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Storage integrity", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "evidence.bin")
	if err := os.WriteFile(source, []byte("known evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(e.StoredPath); err != nil {
		t.Fatal(err)
	}
	report, err := m.CheckStorage()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.MissingObjects) != 1 || report.MissingObjects[0] != e.SHA256 {
		t.Fatalf("missing object not detected: %#v", report)
	}
	if err := os.WriteFile(e.StoredPath, []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	report, err = m.CheckStorage()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.CorruptObjects) != 1 {
		t.Fatalf("corrupt object not detected: %#v", report.CorruptObjects)
	}
	if len(report.MissingObjects) != 0 {
		t.Fatalf("corrupt but present object was incorrectly reported as missing: %#v", report.MissingObjects)
	}
}

func TestImportDuplicateContentReusesObject(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Duplicate import", "")
	if err != nil {
		t.Fatal(err)
	}
	first := filepath.Join(t.TempDir(), "first.bin")
	second := filepath.Join(t.TempDir(), "second.bin")
	content := []byte("same evidence bytes")
	if err := os.WriteFile(first, content, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, content, 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := m.ImportEvidence(c.ID, first)
	if err != nil {
		t.Fatal(err)
	}
	b, err := m.ImportEvidence(c.ID, second)
	if err != nil {
		t.Fatal(err)
	}
	if a.SHA256 != b.SHA256 || a.StoredPath != b.StoredPath {
		t.Fatalf("duplicate content did not reuse the content-addressed object: a=%#v b=%#v", a, b)
	}
	if a.ID == b.ID {
		t.Fatal("duplicate imports must retain distinct evidence record IDs")
	}
	rows, err := m.ListEvidence(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("evidence records=%d, want 2", len(rows))
	}
	if _, err := os.Stat(a.StoredPath); err != nil {
		t.Fatalf("shared object missing: %v", err)
	}
	if count, err := m.VerifyAudit(); err != nil || count != 3 {
		t.Fatalf("audit count=%d err=%v, want 3 events", count, err)
	}
}

func TestCheckStorageReportsSymlinkWithoutFollowingIt(t *testing.T) {
	m := newTestManager(t)
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("outside object store"), 0o600); err != nil {
		t.Fatal(err)
	}
	linkName := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	linkPath := filepath.Join(m.Home, "evidence", "sha256", linkName)
	if err := os.Symlink(target, linkPath); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	report, err := m.CheckStorage()
	if err != nil {
		t.Fatal(err)
	}
	if len(report.CorruptObjects) != 1 || report.CorruptObjects[0] != linkName+" (not a regular file)" {
		t.Fatalf("symlink not safely reported: %#v", report.CorruptObjects)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "outside object store" {
		t.Fatalf("symlink target was unexpectedly changed: %q err=%v", got, err)
	}
}

func TestImportDuplicateContentAcrossCases(t *testing.T) {
	m := newTestManager(t)
	c1, err := m.CreateCase("First case", "")
	if err != nil {
		t.Fatal(err)
	}
	c2, err := m.CreateCase("Second case", "")
	if err != nil {
		t.Fatal(err)
	}
	content := []byte("shared evidence across cases")
	p1 := filepath.Join(t.TempDir(), "first.bin")
	p2 := filepath.Join(t.TempDir(), "second.bin")
	if err := os.WriteFile(p1, content, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p2, content, 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := m.ImportEvidence(c1.ID, p1)
	if err != nil {
		t.Fatal(err)
	}
	b, err := m.ImportEvidence(c2.ID, p2)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == b.ID || a.CaseID == b.CaseID || a.StoredPath != b.StoredPath {
		t.Fatalf("expected separate records sharing object: a=%#v b=%#v", a, b)
	}
	report, err := m.CheckStorage()
	if err != nil {
		t.Fatal(err)
	}
	if report.ReferencedObjects != 1 || report.VerifiedObjects != 1 || len(report.OrphanedObjects) != 0 || len(report.MissingObjects) != 0 {
		t.Fatalf("incorrect shared object reconciliation: %#v", report)
	}
	for _, e := range []Evidence{a, b} {
		_, ok, err := m.VerifyEvidence(e.ID)
		if err != nil || !ok {
			t.Fatalf("verify %s: ok=%v err=%v", e.ID, ok, err)
		}
	}
	if n, err := m.VerifyAudit(); err != nil || n != 4 {
		t.Fatalf("audit count=%d err=%v, want 4", n, err)
	}
}

func TestImportDatabaseFailureLeavesDetectableOrphanWithoutAuditEvent(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Failed transaction", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "evidence.bin")
	if err := os.WriteFile(source, []byte("object survives failed metadata transaction"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := m.DB.Exec("CREATE TRIGGER reject_evidence_insert BEFORE INSERT ON evidence BEGIN SELECT RAISE(ABORT, 'simulated database failure'); END"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ImportEvidence(c.ID, source); err == nil {
		t.Fatal("expected evidence database insert to fail")
	}
	n, err := m.VerifyAudit()
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("failed import added audit event: count=%d, want 1", n)
	}
	report, err := m.CheckStorage()
	if err != nil {
		t.Fatal(err)
	}
	if report.ReferencedObjects != 0 || len(report.OrphanedObjects) != 1 {
		t.Fatalf("orphan not detected: %#v", report)
	}
	orphan := filepath.Join(m.Home, "evidence", "sha256", report.OrphanedObjects[0])
	if _, err := os.Stat(orphan); err != nil {
		t.Fatalf("orphan unexpectedly removed: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(m.Home, "staging"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("staging temp file not cleaned: %#v", entries)
	}
}

func TestVerifyAuditDetectsTamperingWhenDatabaseTriggersAreBypassed(t *testing.T) {
	m := newTestManager(t)
	if _, err := m.CreateCase("Audit tamper detection", ""); err != nil {
		t.Fatal(err)
	}

	// Simulate an administrator bypassing the defense-in-depth triggers.
	for _, statement := range []string{
		"DROP TRIGGER audit_events_no_update",
		"DROP TRIGGER audit_events_no_delete",
	} {
		if _, err := m.DB.Exec(statement); err != nil {
			t.Fatalf("drop audit trigger: %v", err)
		}
	}
	if _, err := m.DB.Exec("UPDATE audit_events SET payload = 'tampered' WHERE sequence = 1"); err != nil {
		t.Fatalf("simulate audit tampering: %v", err)
	}

	if _, err := m.VerifyAudit(); err == nil {
		t.Fatal("VerifyAudit unexpectedly accepted a modified audit event")
	}
}

func TestImportCreatesPrivateEvidenceObject(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Private object permissions", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "private-evidence.bin")
	if err := os.WriteFile(source, []byte("sensitive evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	evidence, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(evidence.StoredPath)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Fatalf("stored evidence permissions=%#o; group/other access must be disabled", info.Mode().Perm())
		}
	}
	entries, err := os.ReadDir(filepath.Join(m.Home, "staging"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("staging directory contains leftovers after successful import: %#v", entries)
	}
}

func TestVerifyEvidenceRejectsSymlinkedStoredObject(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Symlinked stored object", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "evidence.bin")
	if err := os.WriteFile(source, []byte("actual evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}

	target := filepath.Join(t.TempDir(), "outside.bin")
	if err := os.WriteFile(target, []byte("outside target"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "stored-link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := m.DB.Exec("UPDATE evidence SET stored_path=? WHERE id=?", link, e.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.VerifyEvidence(e.ID); err == nil {
		t.Fatal("VerifyEvidence followed a symlinked stored object")
	}
	content, err := os.ReadFile(target)
	if err != nil || string(content) != "outside target" {
		t.Fatalf("symlink target was unexpectedly changed: %q err=%v", content, err)
	}
}

func TestVerifyAuditDetectsSequenceTampering(t *testing.T) {
	m := newTestManager(t)
	if _, err := m.CreateCase("Audit sequence tamper", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := m.DB.Exec("DROP TRIGGER audit_events_no_update"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.DB.Exec("UPDATE audit_events SET sequence=7 WHERE sequence=1"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.VerifyAudit(); err == nil {
		t.Fatal("VerifyAudit accepted a modified audit sequence")
	}
}

func TestVerifyEvidenceRejectsDatabasePathSubstitution(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Database path substitution", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "evidence.bin")
	if err := os.WriteFile(source, []byte("canonical evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.bin")
	if err := os.WriteFile(outside, []byte("outside file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := m.DB.Exec("UPDATE evidence SET stored_path=? WHERE id=?", outside, e.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.VerifyEvidence(e.ID); err == nil {
		t.Fatal("VerifyEvidence accepted a database path outside canonical object storage")
	}
}

func TestCheckStorageKeepsPathMismatchedRecordReferenced(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Storage path mismatch", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "evidence.bin")
	if err := os.WriteFile(source, []byte("canonical evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.bin")
	if err := os.WriteFile(outside, []byte("outside file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := m.DB.Exec("UPDATE evidence SET stored_path=? WHERE id=?", outside, e.ID); err != nil {
		t.Fatal(err)
	}
	report, err := m.CheckStorage()
	if err != nil {
		t.Fatal(err)
	}
	if report.ReferencedObjects != 1 || report.VerifiedObjects != 1 {
		t.Fatalf("canonical object was not tracked as referenced: %#v", report)
	}
	if len(report.CorruptObjects) != 1 || report.CorruptObjects[0] != e.SHA256+" (database path mismatch)" {
		t.Fatalf("path mismatch not reported exactly once: %#v", report.CorruptObjects)
	}
	if len(report.OrphanedObjects) != 0 || len(report.MissingObjects) != 0 {
		t.Fatalf("path mismatch caused misleading orphan/missing reports: %#v", report)
	}
}

func TestListAuditReturnsEventsInSequenceOrder(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Audit listing", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "evidence.bin")
	if err := os.WriteFile(source, []byte("audit listing evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.RecordCustody(e.ID, "transferred", "Handed to reviewer"); err != nil {
		t.Fatal(err)
	}
	events, err := m.ListAudit()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatalf("audit event count=%d, want 3", len(events))
	}
	wantTypes := []string{"case.created", "evidence.imported", "custody.recorded"}
	for i, want := range wantTypes {
		if events[i].Sequence != int64(i+1) || events[i].EventType != want {
			t.Fatalf("event %d = %#v, want sequence %d and type %q", i, events[i], i+1, want)
		}
	}
	if events[2].SubjectID != e.ID || events[2].Payload == "" {
		t.Fatalf("custody event missing subject or payload: %#v", events[2])
	}
}

func TestExportEvidenceVerifiesCopyAndRefusesOverwrite(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Evidence export", "")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(t.TempDir(), "source.bin")
	content := []byte("verified evidence export")
	if err := os.WriteFile(source, content, 0o600); err != nil {
		t.Fatal(err)
	}
	e, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(t.TempDir(), "exported.bin")
	gotPath, err := m.ExportEvidence(e.ID, destination)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != destination {
		t.Fatalf("export path=%q, want %q", gotPath, destination)
	}
	got, err := os.ReadFile(destination)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(content) {
		t.Fatalf("exported content=%q, want %q", got, content)
	}
	if _, err := m.ExportEvidence(e.ID, destination); err == nil {
		t.Fatal("export unexpectedly overwrote an existing destination")
	}
	got, err = os.ReadFile(destination)
	if err != nil || string(got) != string(content) {
		t.Fatalf("existing destination changed after rejected overwrite: %q err=%v", got, err)
	}
	events, err := m.ListAudit()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 || events[2].EventType != "evidence.exported" || events[2].SubjectID != e.ID {
		t.Fatalf("export event missing from audit log: %#v", events)
	}
	if n, err := m.VerifyAudit(); err != nil || n != 3 {
		t.Fatalf("audit verification count=%d err=%v", n, err)
	}
}
