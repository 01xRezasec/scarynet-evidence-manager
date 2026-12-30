package hash

import (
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
