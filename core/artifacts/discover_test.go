package artifacts

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverFromBinLayout(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	art := filepath.Join(root, "artifacts")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(art, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(art, "ComPhone.apk"), []byte("apk"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(art, "ComPhone.exe"), []byte("exe"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := Discover(bin)
	if got["android"] == "" {
		t.Fatalf("expected android apk from ../artifacts, got %#v", got)
	}
	if got["windows"] == "" {
		t.Fatalf("expected windows exe, got %#v", got)
	}
}
