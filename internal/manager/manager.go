package manager

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/01xRezasec/scarynet-evidence-manager/internal/store"
)

const genesisHash = "0000000000000000000000000000000000000000000000000000000000000000"

type Manager struct {
	Home string
	DB   *sql.DB
}

type Case struct {
	ID        string
	Title     string
	Notes     string
	Status    string
	CreatedAt string
}

type Evidence struct {
	ID           string
	CaseID       string
	OriginalName string
	SHA256       string
	SizeBytes    int64
	StoredPath   string
	ImportedAt   string
}

type auditPayload struct {
	EventID    string `json:"event_id"`
	EventType  string `json:"event_type"`
	SubjectID  string `json:"subject_id"`
	Actor      string `json:"actor"`
	OccurredAt string `json:"occurred_at"`
	Payload    string `json:"payload"`
	Previous   string `json:"previous_hash"`
}

type AuditEvent struct {
	Sequence   int64
	EventID    string
	EventType  string
	SubjectID  string
	Actor      string
	OccurredAt string
	Payload    string
	Previous   string
	Hash       string
}

func Open(home string) (*Manager, error) {
	db, err := store.Open(home)
	if err != nil {
		return nil, err
	}
	return &Manager{Home: home, DB: db}, nil
}

func (m *Manager) Close() error { return m.DB.Close() }

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate identifier: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func actorName() string {
	u, err := user.Current()
	if err == nil && u.Username != "" {
		return u.Username
	}
	return "unknown"
}

func appendAudit(tx *sql.Tx, eventType, subjectID, payload string) error {
	var previous string
	err := tx.QueryRow("SELECT event_hash FROM audit_events ORDER BY sequence DESC LIMIT 1").Scan(&previous)
	if errors.Is(err, sql.ErrNoRows) {
		previous = genesisHash
	} else if err != nil {
		return fmt.Errorf("read previous audit hash: %w", err)
	}
	id, err := newID()
	if err != nil {
		return err
	}
	event := auditPayload{
		EventID: id, EventType: eventType, SubjectID: subjectID,
		Actor: actorName(), OccurredAt: nowUTC(), Payload: payload, Previous: previous,
	}
	canonical, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("serialize audit event: %w", err)
	}
	sum := sha256.Sum256(canonical)
	hash := hex.EncodeToString(sum[:])
	_, err = tx.Exec(
		"INSERT INTO audit_events(event_id,event_type,subject_id,actor,occurred_at,payload,previous_hash,event_hash) VALUES(?,?,?,?,?,?,?,?)",
		event.EventID, event.EventType, event.SubjectID, event.Actor, event.OccurredAt, event.Payload, event.Previous, hash,
	)
	if err != nil {
		return fmt.Errorf("append audit event: %w", err)
	}
	return nil
}

func (m *Manager) CreateCase(title, notes string) (Case, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Case{}, errors.New("case title must not be empty")
	}
	id, err := newID()
	if err != nil {
		return Case{}, err
	}
	c := Case{ID: id, Title: title, Notes: strings.TrimSpace(notes), Status: "open", CreatedAt: nowUTC()}
	tx, err := m.DB.Begin()
	if err != nil {
		return Case{}, fmt.Errorf("begin case transaction: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("INSERT INTO cases(id,title,notes,created_at,status) VALUES(?,?,?,?,?)", c.ID, c.Title, c.Notes, c.CreatedAt, c.Status); err != nil {
		return Case{}, fmt.Errorf("create case: %w", err)
	}
	payload, _ := json.Marshal(map[string]string{"title": c.Title})
	if err := appendAudit(tx, "case.created", c.ID, string(payload)); err != nil {
		return Case{}, err
	}
	if err := tx.Commit(); err != nil {
		return Case{}, fmt.Errorf("commit case: %w", err)
	}
	return c, nil
}

func (m *Manager) ListCases() ([]Case, error) {
	rows, err := m.DB.Query("SELECT id,title,notes,status,created_at FROM cases ORDER BY created_at DESC")
	if err != nil {
		return nil, fmt.Errorf("list cases: %w", err)
	}
	defer rows.Close()
	var out []Case
	for rows.Next() {
		var c Case
		if err := rows.Scan(&c.ID, &c.Title, &c.Notes, &c.Status, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("read case: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (m *Manager) ImportEvidence(caseID, sourcePath string) (Evidence, error) {
	var exists int
	if err := m.DB.QueryRow("SELECT 1 FROM cases WHERE id=? AND status='open'", caseID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Evidence{}, errors.New("case does not exist or is closed")
		}
		return Evidence{}, fmt.Errorf("check case: %w", err)
	}
	absSource, err := filepath.Abs(sourcePath)
	if err != nil {
		return Evidence{}, fmt.Errorf("resolve evidence path: %w", err)
	}
	before, err := os.Lstat(absSource)
	if err != nil {
		return Evidence{}, fmt.Errorf("inspect evidence source: %w", err)
	}
	if before.Mode()&os.ModeSymlink != 0 || !before.Mode().IsRegular() {
		return Evidence{}, errors.New("evidence source must be a regular file, not a symlink")
	}
	src, err := os.Open(absSource)
	if err != nil {
		return Evidence{}, fmt.Errorf("open evidence source: %w", err)
	}
	defer src.Close()
	opened, err := src.Stat()
	if err != nil {
		return Evidence{}, fmt.Errorf("stat evidence source: %w", err)
	}
	if !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
		return Evidence{}, errors.New("evidence source changed during inspection")
	}

	stagingDir := filepath.Join(m.Home, "staging")
	tmp, err := os.CreateTemp(stagingDir, "import-*.part")
	if err != nil {
		return Evidence{}, fmt.Errorf("create staging file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	h := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(tmp, h), src)
	if copyErr != nil {
		tmp.Close()
		return Evidence{}, fmt.Errorf("copy evidence to staging: %w", copyErr)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return Evidence{}, fmt.Errorf("sync staged evidence: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return Evidence{}, fmt.Errorf("close staged evidence: %w", err)
	}
	// Detect ordinary source replacement or mutation during the copy. This is
	// a best-effort race check; callers should not modify evidence while importing.
	after, statErr := src.Stat()
	if statErr != nil {
		_ = tmp.Close()
		return Evidence{}, fmt.Errorf("restat evidence source: %w", statErr)
	}
	if !os.SameFile(opened, after) || opened.Size() != after.Size() ||
		!opened.ModTime().Equal(after.ModTime()) || size != after.Size() {
		_ = tmp.Close()
		return Evidence{}, errors.New("evidence source changed while it was being imported")
	}

	digest := hex.EncodeToString(h.Sum(nil))
	objectDir := filepath.Join(m.Home, "evidence", "sha256")
	if err := os.MkdirAll(objectDir, 0o700); err != nil {
		return Evidence{}, fmt.Errorf("create evidence object directory: %w", err)
	}
	destination := filepath.Join(objectDir, digest)
	if err := os.Link(tmpPath, destination); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return Evidence{}, fmt.Errorf("place content-addressed evidence object: %w", err)
		}

		existingDigest, existingSize, verifyErr := fileDigest(destination)
		if verifyErr != nil || existingDigest != digest || existingSize != size {
			return Evidence{}, errors.New("existing content-addressed object failed integrity validation")
		}
	}
	id, err := newID()
	if err != nil {
		return Evidence{}, err
	}
	e := Evidence{
		ID: id, CaseID: caseID, OriginalName: filepath.Base(absSource),
		SHA256: digest, SizeBytes: size, StoredPath: destination, ImportedAt: nowUTC(),
	}
	tx, err := m.DB.Begin()
	if err != nil {
		return Evidence{}, fmt.Errorf("begin evidence transaction: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("INSERT INTO evidence(id,case_id,original_name,sha256,size_bytes,stored_path,imported_at) VALUES(?,?,?,?,?,?,?)",
		e.ID, e.CaseID, e.OriginalName, e.SHA256, e.SizeBytes, e.StoredPath, e.ImportedAt); err != nil {
		return Evidence{}, fmt.Errorf("record evidence: %w", err)
	}
	payload, _ := json.Marshal(map[string]any{"sha256": e.SHA256, "size_bytes": e.SizeBytes, "name": e.OriginalName})
	if err := appendAudit(tx, "evidence.imported", e.ID, string(payload)); err != nil {
		return Evidence{}, err
	}
	if err := tx.Commit(); err != nil {
		return Evidence{}, fmt.Errorf("commit evidence import: %w", err)
	}
	return e, nil
}

func (m *Manager) RecordCustody(evidenceID, action, note string) error {
	action = strings.TrimSpace(action)
	note = strings.TrimSpace(note)
	if action == "" {
		return errors.New("custody action must not be empty")
	}
	if len(action) > 64 {
		return errors.New("custody action must be 64 characters or fewer")
	}
	if len(note) > 4096 {
		return errors.New("custody note must be 4096 characters or fewer")
	}
	var exists int
	if err := m.DB.QueryRow("SELECT 1 FROM evidence WHERE id=?", evidenceID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("evidence record not found")
		}
		return fmt.Errorf("check evidence record: %w", err)
	}
	payload, err := json.Marshal(map[string]string{"action": action, "note": note})
	if err != nil {
		return fmt.Errorf("serialize custody event: %w", err)
	}
	tx, err := m.DB.Begin()
	if err != nil {
		return fmt.Errorf("begin custody transaction: %w", err)
	}
	defer tx.Rollback()
	if err := appendAudit(tx, "custody.recorded", evidenceID, string(payload)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit custody event: %w", err)
	}
	return nil
}

func fileDigest(path string) (string, int64, error) {
	// Inspect the path without following links, then verify that the opened
	// descriptor still refers to the same regular file.
	before, err := os.Lstat(path)
	if err != nil {
		return "", 0, fmt.Errorf("inspect stored object path: %w", err)
	}
	if before.Mode()&os.ModeSymlink != 0 || !before.Mode().IsRegular() {
		return "", 0, errors.New("stored object is not a regular file")
	}

	f, err := os.Open(path)
	if err != nil {
		return "", 0, fmt.Errorf("open stored object: %w", err)
	}
	defer f.Close()

	opened, err := f.Stat()
	if err != nil {
		return "", 0, fmt.Errorf("inspect opened stored object: %w", err)
	}
	if !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
		return "", 0, errors.New("stored object changed during inspection")
	}

	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", n, fmt.Errorf("hash stored object: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func (m *Manager) ListEvidence(caseID string) ([]Evidence, error) {
	rows, err := m.DB.Query("SELECT id,case_id,original_name,sha256,size_bytes,stored_path,imported_at FROM evidence WHERE case_id=? ORDER BY imported_at DESC", caseID)
	if err != nil {
		return nil, fmt.Errorf("list evidence: %w", err)
	}
	defer rows.Close()
	var out []Evidence
	for rows.Next() {
		var e Evidence
		if err := rows.Scan(&e.ID, &e.CaseID, &e.OriginalName, &e.SHA256, &e.SizeBytes, &e.StoredPath, &e.ImportedAt); err != nil {
			return nil, fmt.Errorf("read evidence: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (m *Manager) VerifyEvidence(evidenceID string) (Evidence, bool, error) {
	var e Evidence
	err := m.DB.QueryRow("SELECT id,case_id,original_name,sha256,size_bytes,stored_path,imported_at FROM evidence WHERE id=?", evidenceID).
		Scan(&e.ID, &e.CaseID, &e.OriginalName, &e.SHA256, &e.SizeBytes, &e.StoredPath, &e.ImportedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return e, false, errors.New("evidence record not found")
		}
		return e, false, fmt.Errorf("read evidence record: %w", err)
	}
	if len(e.SHA256) != sha256.Size*2 || strings.ToLower(e.SHA256) != e.SHA256 {
		return e, false, errors.New("evidence record contains an invalid SHA-256 digest")
	}
	if _, err := hex.DecodeString(e.SHA256); err != nil {
		return e, false, errors.New("evidence record contains an invalid SHA-256 digest")
	}
	expectedPath := filepath.Join(m.Home, "evidence", "sha256", e.SHA256)
	if filepath.Clean(e.StoredPath) != filepath.Clean(expectedPath) {
		return e, false, errors.New("evidence record points outside its canonical content-addressed storage path")
	}

	digest, size, err := fileDigest(expectedPath)
	if err != nil {
		return e, false, fmt.Errorf("verify stored evidence: %w", err)
	}
	return e, digest == e.SHA256 && size == e.SizeBytes, nil
}

type StorageReport struct {
	ReferencedObjects int
	VerifiedObjects   int
	OrphanedObjects   []string
	CorruptObjects    []string
	MissingObjects    []string
	StagingFiles      []string
}

// CheckStorage performs a read-only reconciliation between the evidence
// database and the content-addressed object store. It never deletes or
// modifies files; operators must review any recovery action separately.
func (m *Manager) CheckStorage() (StorageReport, error) {
	report := StorageReport{}
	objectDir := filepath.Join(m.Home, "evidence", "sha256")
	stagingDir := filepath.Join(m.Home, "staging")

	rows, err := m.DB.Query("SELECT sha256, stored_path, size_bytes FROM evidence")
	if err != nil {
		return report, fmt.Errorf("read evidence references: %w", err)
	}
	type objectReference struct {
		path        string
		size        int64
		sizeChanged bool
	}
	referenced := make(map[string]objectReference)
	for rows.Next() {
		var digest, storedPath string
		var size int64
		if err := rows.Scan(&digest, &storedPath, &size); err != nil {
			rows.Close()
			return report, fmt.Errorf("read evidence reference: %w", err)
		}
		expected := filepath.Join(objectDir, digest)
		if existing, ok := referenced[digest]; ok {
			if existing.size != size {
				existing.sizeChanged = true
				referenced[digest] = existing
			}
		} else {
			referenced[digest] = objectReference{path: expected, size: size}
		}
		if filepath.Clean(storedPath) != filepath.Clean(expected) {
			report.CorruptObjects = append(report.CorruptObjects, digest+" (database path mismatch)")
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return report, fmt.Errorf("iterate evidence references: %w", err)
	}
	if err := rows.Close(); err != nil {
		return report, fmt.Errorf("close evidence references: %w", err)
	}
	report.ReferencedObjects = len(referenced)

	entries, err := os.ReadDir(objectDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return report, fmt.Errorf("read evidence object directory: %w", err)
	}
	seen := make(map[string]bool)
	for _, entry := range entries {
		name := entry.Name()
		path := filepath.Join(objectDir, name)
		info, infoErr := entry.Info()
		if infoErr != nil {
			report.CorruptObjects = append(report.CorruptObjects, name+" (cannot inspect object)")
			continue
		}
		// DirEntry.Info reports the link itself for symlinks. Never hash a
		// symlink target while reconciling untrusted workspace contents.
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			report.CorruptObjects = append(report.CorruptObjects, name+" (not a regular file)")
			continue
		}
		if len(name) != 64 {
			report.CorruptObjects = append(report.CorruptObjects, name+" (invalid object name)")
			continue
		}
		if _, err := hex.DecodeString(name); err != nil || strings.ToLower(name) != name {
			report.CorruptObjects = append(report.CorruptObjects, name+" (invalid SHA-256 name)")
			continue
		}
		digest, size, err := fileDigest(path)
		if err != nil || digest != name {
			report.CorruptObjects = append(report.CorruptObjects, name+" (content digest mismatch)")
			continue
		}
		seen[name] = true
		if reference, ok := referenced[name]; ok {
			report.VerifiedObjects++
			if reference.sizeChanged || reference.size != size {
				report.CorruptObjects = append(report.CorruptObjects, name+" (database size mismatch)")
			}
		} else {
			report.OrphanedObjects = append(report.OrphanedObjects, name)
		}
	}
	for digest := range referenced {
		if !seen[digest] {
			report.MissingObjects = append(report.MissingObjects, digest)
		}
	}
	staging, err := os.ReadDir(stagingDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return report, fmt.Errorf("read staging directory: %w", err)
	}
	for _, entry := range staging {
		report.StagingFiles = append(report.StagingFiles, entry.Name())
	}
	sort.Strings(report.OrphanedObjects)
	sort.Strings(report.CorruptObjects)
	sort.Strings(report.MissingObjects)
	sort.Strings(report.StagingFiles)
	return report, nil
}

// ListAudit returns audit events in their recorded sequence order.
func (m *Manager) ListAudit() ([]AuditEvent, error) {
	rows, err := m.DB.Query("SELECT sequence,event_id,event_type,subject_id,actor,occurred_at,payload,previous_hash,event_hash FROM audit_events ORDER BY sequence")
	if err != nil {
		return nil, fmt.Errorf("list audit events: %w", err)
	}
	defer rows.Close()

	var events []AuditEvent
	for rows.Next() {
		var event AuditEvent
		if err := rows.Scan(
			&event.Sequence,
			&event.EventID,
			&event.EventType,
			&event.SubjectID,
			&event.Actor,
			&event.OccurredAt,
			&event.Payload,
			&event.Previous,
			&event.Hash,
		); err != nil {
			return nil, fmt.Errorf("read audit event: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit events: %w", err)
	}
	return events, nil
}

// ExportEvidence verifies the stored object, writes a new copy without overwriting
// an existing destination, verifies the copied bytes, and records the export.
func (m *Manager) ExportEvidence(evidenceID, destinationPath string) (string, error) {
	e, ok, err := m.VerifyEvidence(evidenceID)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", errors.New("evidence integrity verification failed; export refused")
	}
	destination, err := filepath.Abs(destinationPath)
	if err != nil {
		return "", fmt.Errorf("resolve export destination: %w", err)
	}
	sourceInfo, err := os.Lstat(e.StoredPath)
	if err != nil {
		return "", fmt.Errorf("inspect evidence object: %w", err)
	}
	if sourceInfo.Mode()&os.ModeSymlink != 0 || !sourceInfo.Mode().IsRegular() {
		return "", errors.New("evidence object is not a regular file")
	}
	src, err := os.Open(e.StoredPath)
	if err != nil {
		return "", fmt.Errorf("open evidence object: %w", err)
	}
	defer src.Close()
	openedInfo, err := src.Stat()
	if err != nil {
		return "", fmt.Errorf("inspect opened evidence object: %w", err)
	}
	if !openedInfo.Mode().IsRegular() || !os.SameFile(sourceInfo, openedInfo) {
		return "", errors.New("evidence object changed during export inspection")
	}
	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", fmt.Errorf("create export destination without overwrite: %w", err)
	}
	created := true
	defer func() {
		if created {
			_ = os.Remove(destination)
		}
	}()
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(out, h), src)
	if copyErr != nil {
		_ = out.Close()
		return "", fmt.Errorf("copy evidence to export destination: %w", copyErr)
	}
	if n != e.SizeBytes || hex.EncodeToString(h.Sum(nil)) != e.SHA256 {
		_ = out.Close()
		return "", errors.New("evidence changed during export; exported copy rejected")
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return "", fmt.Errorf("sync exported evidence: %w", err)
	}
	if err := out.Close(); err != nil {
		return "", fmt.Errorf("close exported evidence: %w", err)
	}
	tx, err := m.DB.Begin()
	if err != nil {
		return "", fmt.Errorf("begin evidence export audit transaction: %w", err)
	}
	defer tx.Rollback()
	payload, _ := json.Marshal(map[string]any{"sha256": e.SHA256, "size_bytes": e.SizeBytes})
	if err := appendAudit(tx, "evidence.exported", e.ID, string(payload)); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit evidence export audit event: %w", err)
	}
	created = false
	return destination, nil
}

func (m *Manager) VerifyAudit() (int, error) {
	rows, err := m.DB.Query("SELECT sequence,event_id,event_type,subject_id,actor,occurred_at,payload,previous_hash,event_hash FROM audit_events ORDER BY sequence")
	if err != nil {
		return 0, fmt.Errorf("read audit log: %w", err)
	}
	defer rows.Close()
	expectedPrevious := genesisHash
	expectedSequence := int64(1)
	count := 0
	for rows.Next() {
		var e AuditEvent
		if err := rows.Scan(&e.Sequence, &e.EventID, &e.EventType, &e.SubjectID, &e.Actor, &e.OccurredAt, &e.Payload, &e.Previous, &e.Hash); err != nil {
			return count, fmt.Errorf("read audit event: %w", err)
		}
		if e.Sequence != expectedSequence {
			return count, fmt.Errorf("audit chain broken at sequence %d: unexpected sequence number (want %d)", e.Sequence, expectedSequence)
		}
		if e.Previous != expectedPrevious {
			return count, fmt.Errorf("audit chain broken at sequence %d: previous hash mismatch", e.Sequence)
		}
		canonical, err := json.Marshal(auditPayload{EventID: e.EventID, EventType: e.EventType, SubjectID: e.SubjectID, Actor: e.Actor, OccurredAt: e.OccurredAt, Payload: e.Payload, Previous: e.Previous})
		if err != nil {
			return count, fmt.Errorf("serialize audit event %d: %w", e.Sequence, err)
		}
		sum := sha256.Sum256(canonical)
		actual := hex.EncodeToString(sum[:])
		if actual != e.Hash {
			return count, fmt.Errorf("audit chain broken at sequence %d: event hash mismatch", e.Sequence)
		}
		expectedPrevious = e.Hash
		expectedSequence++
		count++
	}
	if err := rows.Err(); err != nil {
		return count, err
	}
	return count, nil
}
