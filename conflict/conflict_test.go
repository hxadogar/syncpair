package conflict

import (
	"testing"

	"github.com/hxadogar/syncpair/diff"
	"github.com/hxadogar/syncpair/manifest"
)

func TestDetect(t *testing.T) {
	source := []diff.Change{
		{Path: "a.txt", Kind: diff.Modified, Current: &manifest.Entry{Hash: "left"}},
		{Path: "b.txt", Kind: diff.Added, Current: &manifest.Entry{Hash: "new"}},
	}
	target := []diff.Change{
		{Path: "a.txt", Kind: diff.Modified, Current: &manifest.Entry{Hash: "right"}},
	}

	conflicts := Detect(source, target)
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}
	if conflicts[0].Path != "a.txt" {
		t.Fatalf("unexpected conflict path: %s", conflicts[0].Path)
	}
}
