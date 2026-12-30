package manager

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func runConcurrently[T any](t *testing.T, count int, operation func(int) (T, error)) []T {
	t.Helper()

	start := make(chan struct{})
	type result struct {
		index int
		value T
		err   error
	}
	results := make(chan result, count)

	var workers sync.WaitGroup
	workers.Add(count)
	for i := 0; i < count; i++ {
		i := i
		go func() {
			defer workers.Done()
			<-start
			value, err := operation(i)
			results <- result{index: i, value: value, err: err}
		}()
	}

	close(start)
	workers.Wait()
	close(results)

	values := make([]T, count)
	for result := range results {
		if result.err != nil {
			t.Errorf("concurrent operation %d failed: %v", result.index, result.err)
			continue
		}
		values[result.index] = result.value
	}
	if t.Failed() {
		t.FailNow()
	}
	return values
}

func TestConcurrentDistinctImportsPreserveEvidenceAndAuditChain(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Concurrent distinct imports", "")
	if err != nil {
		t.Fatal(err)
	}

	const workers = 8
	sources := make([]string, workers)
	for i := range sources {
		sources[i] = filepath.Join(t.TempDir(), fmt.Sprintf("evidence-%02d.bin", i))
		content := []byte(fmt.Sprintf("independent evidence payload %02d", i))
		if err := os.WriteFile(sources[i], content, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	imported := runConcurrently(t, workers, func(i int) (Evidence, error) {
		return m.ImportEvidence(c.ID, sources[i])
	})

	seenIDs := make(map[string]bool, workers)
	for _, evidence := range imported {
		if evidence.ID == "" || seenIDs[evidence.ID] {
			t.Fatalf("missing or duplicate evidence ID: %q", evidence.ID)
		}
		seenIDs[evidence.ID] = true
		_, valid, err := m.VerifyEvidence(evidence.ID)
		if err != nil || !valid {
			t.Fatalf("evidence %s failed verification: valid=%v err=%v", evidence.ID, valid, err)
		}
	}

	listed, err := m.ListEvidence(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != workers {
		t.Fatalf("evidence records=%d, want %d", len(listed), workers)
	}

	report, err := m.CheckStorage()
	if err != nil {
		t.Fatal(err)
	}
	if report.ReferencedObjects != workers || report.VerifiedObjects != workers ||
		len(report.OrphanedObjects) != 0 || len(report.CorruptObjects) != 0 ||
		len(report.MissingObjects) != 0 || len(report.StagingFiles) != 0 {
		t.Fatalf("unexpected storage reconciliation after concurrent imports: %#v", report)
	}

	auditCount, err := m.VerifyAudit()
	if err != nil {
		t.Fatal(err)
	}
	if auditCount != workers+1 {
		t.Fatalf("audit events=%d, want %d", auditCount, workers+1)
	}
}

func TestConcurrentDuplicateImportsShareOneObject(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Concurrent duplicate imports", "")
	if err != nil {
		t.Fatal(err)
	}

	const workers = 8
	content := []byte("identical evidence imported concurrently")
	sources := make([]string, workers)
	for i := range sources {
		sources[i] = filepath.Join(t.TempDir(), fmt.Sprintf("duplicate-%02d.bin", i))
		if err := os.WriteFile(sources[i], content, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	imported := runConcurrently(t, workers, func(i int) (Evidence, error) {
		return m.ImportEvidence(c.ID, sources[i])
	})

	seenIDs := make(map[string]bool, workers)
	var sharedPath, sharedDigest string
	for i, evidence := range imported {
		if evidence.ID == "" || seenIDs[evidence.ID] {
			t.Fatalf("missing or duplicate evidence ID: %q", evidence.ID)
		}
		seenIDs[evidence.ID] = true
		if i == 0 {
			sharedPath, sharedDigest = evidence.StoredPath, evidence.SHA256
		} else if evidence.StoredPath != sharedPath || evidence.SHA256 != sharedDigest {
			t.Fatalf("duplicate imports did not converge on one object: %#v", evidence)
		}
		_, valid, err := m.VerifyEvidence(evidence.ID)
		if err != nil || !valid {
			t.Fatalf("evidence %s failed verification: valid=%v err=%v", evidence.ID, valid, err)
		}
	}

	listed, err := m.ListEvidence(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != workers {
		t.Fatalf("evidence records=%d, want %d", len(listed), workers)
	}
	if _, err := os.Stat(sharedPath); err != nil {
		t.Fatalf("shared content object is missing: %v", err)
	}

	report, err := m.CheckStorage()
	if err != nil {
		t.Fatal(err)
	}
	if report.ReferencedObjects != 1 || report.VerifiedObjects != 1 ||
		len(report.OrphanedObjects) != 0 || len(report.CorruptObjects) != 0 ||
		len(report.MissingObjects) != 0 || len(report.StagingFiles) != 0 {
		t.Fatalf("unexpected storage reconciliation for duplicate imports: %#v", report)
	}

	auditCount, err := m.VerifyAudit()
	if err != nil {
		t.Fatal(err)
	}
	if auditCount != workers+1 {
		t.Fatalf("audit events=%d, want %d", auditCount, workers+1)
	}
}

func TestConcurrentCustodyEventsPreserveAuditChain(t *testing.T) {
	m := newTestManager(t)
	c, err := m.CreateCase("Concurrent custody events", "")
	if err != nil {
		t.Fatal(err)
	}

	source := filepath.Join(t.TempDir(), "custody-evidence.bin")
	if err := os.WriteFile(source, []byte("custody audit concurrency"), 0o600); err != nil {
		t.Fatal(err)
	}
	evidence, err := m.ImportEvidence(c.ID, source)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 12
	_ = runConcurrently(t, workers, func(i int) (struct{}, error) {
		err := m.RecordCustody(evidence.ID, "transferred", fmt.Sprintf("Concurrent custody event %02d", i))
		return struct{}{}, err
	})

	auditCount, err := m.VerifyAudit()
	if err != nil {
		t.Fatal(err)
	}
	if auditCount != workers+2 {
		t.Fatalf("audit events=%d, want %d", auditCount, workers+2)
	}
}
