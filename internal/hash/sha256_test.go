package hash

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestReaderKnownDigest(t *testing.T) {
	got, size, err := Reader(strings.NewReader("abc"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got != want {
		t.Fatalf("digest = %s, want %s", got, want)
	}
	if size != 3 {
		t.Fatalf("size = %d, want 3", size)
	}
}

func TestFileHashesRegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "evidence.bin")
	if err := os.WriteFile(path, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, size, err := File(path)
	if err != nil {
		t.Fatal(err)
	}
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got != want || size != 3 {
		t.Fatalf("File() = (%s, %d), want (%s, 3)", got, size, want)
	}
}

func TestFileRejectsSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation may require elevated privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "target.bin")
	link := filepath.Join(dir, "evidence-link")
	if err := os.WriteFile(target, []byte("sensitive evidence"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, _, err := File(link); err == nil {
		t.Fatal("File() accepted a symlink")
	}
}
