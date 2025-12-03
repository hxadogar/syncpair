package manifest

import "testing"

func TestSaveAndLoad(t *testing.T) {
	root := t.TempDir()
	files := map[string]Entry{
		"hello.txt": {Path: "hello.txt", Hash: "abc"},
	}

	if err := Save(root, "/peer", files); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	loaded, err := Load(root)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if loaded.LastPeer != "/peer" {
		t.Fatalf("unexpected last peer: %q", loaded.LastPeer)
	}
	if _, ok := loaded.FileStates["hello.txt"]; !ok {
		t.Fatalf("expected hello.txt in manifest")
	}
}
