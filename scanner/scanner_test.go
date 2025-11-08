package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDirHonorsIgnoreFile(t *testing.T) {
	root := t.TempDir()

	writeFile(t, filepath.Join(root, "keep.txt"), "keep")
	writeFile(t, filepath.Join(root, "skip.log"), "skip")
	writeFile(t, filepath.Join(root, ".syncpairignore"), "*.log\n")

	state, err := ScanDir(root)
	if err != nil {
		t.Fatalf("ScanDir returned error: %v", err)
	}

	if _, ok := state["keep.txt"]; !ok {
		t.Fatalf("expected keep.txt in scan results")
	}
	if _, ok := state["skip.log"]; ok {
		t.Fatalf("expected skip.log to be ignored")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
}
