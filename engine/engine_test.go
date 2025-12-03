package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hxadogar/syncpair/conflict"
)

func TestSyncCopiesMissingFiles(t *testing.T) {
	source := t.TempDir()
	target := t.TempDir()

	writeFile(t, filepath.Join(source, "nested", "hello.txt"), "hello")

	result, err := Sync(Config{
		SourceDir:  source,
		TargetDir:  target,
		OnConflict: conflict.Skip,
	})
	if err != nil {
		t.Fatalf("Sync returned error: %v", err)
	}
	if len(result.Actions) == 0 {
		t.Fatalf("expected at least one action")
	}

	data, err := os.ReadFile(filepath.Join(target, "nested", "hello.txt"))
	if err != nil {
		t.Fatalf("failed to read synced file: %v", err)
	}
	if string(data) != "hello" {
		t.Fatalf("unexpected file content: %q", data)
	}
}

func TestSyncDetectsConflictOnInitialRun(t *testing.T) {
	source := t.TempDir()
	target := t.TempDir()

	writeFile(t, filepath.Join(source, "shared.txt"), "left")
	writeFile(t, filepath.Join(target, "shared.txt"), "right")

	result, err := Sync(Config{
		SourceDir:  source,
		TargetDir:  target,
		DryRun:     true,
		OnConflict: conflict.Skip,
	})
	if err != nil {
		t.Fatalf("Sync returned error: %v", err)
	}
	if len(result.Conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(result.Conflicts))
	}
}

func TestSyncKeepBothRenamesTargetVersion(t *testing.T) {
	source := t.TempDir()
	target := t.TempDir()

	writeFile(t, filepath.Join(source, "shared.txt"), "left")
	writeFile(t, filepath.Join(target, "shared.txt"), "right")

	_, err := Sync(Config{
		SourceDir:  source,
		TargetDir:  target,
		OnConflict: conflict.KeepBoth,
	})
	if err != nil {
		t.Fatalf("Sync returned error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(source, "shared.target.txt"))
	if err != nil {
		t.Fatalf("expected preserved target version: %v", err)
	}
	if string(data) != "right" {
		t.Fatalf("unexpected preserved content: %q", data)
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
