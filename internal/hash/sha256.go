package hash

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

func Reader(r io.Reader) (string, int64, error) {
	h := sha256.New()
	n, err := io.Copy(h, r)
	if err != nil {
		return "", n, fmt.Errorf("hash input: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// File hashes a regular file without accepting a symlink path. The file
// descriptor is checked against the initial lstat result to detect replacement
// between path inspection and opening.
func File(path string) (string, int64, error) {
	before, err := os.Lstat(path)
	if err != nil {
		return "", 0, fmt.Errorf("inspect file path: %w", err)
	}
	if before.Mode()&os.ModeSymlink != 0 || !before.Mode().IsRegular() {
		return "", 0, fmt.Errorf("input is not a regular file (symlinks are not accepted)")
	}

	f, err := os.Open(path)
	if err != nil {
		return "", 0, fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	opened, err := f.Stat()
	if err != nil {
		return "", 0, fmt.Errorf("stat opened file: %w", err)
	}
	if !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
		return "", 0, fmt.Errorf("file changed during inspection")
	}
	return Reader(f)
}
