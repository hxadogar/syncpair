package conflict

import (
	"testing"

	"github.com/hxadogar/syncpair/diff"
)

func TestDetect(t *testing.T) {
	source := []diff.Change{
		{Path: "a.txt", Kind: diff.Modified},
		{Path: "b.txt", Kind: diff.Added},
	}
	target := []diff.Change{
		{Path: "a.txt", Kind: diff.Modified},
	}

	conflicts := Detect(source, target)
	if len(conflicts) != 1 {
		t.Fatalf("expected 1 conflict, got %d", len(conflicts))
	}
	if conflicts[0].Path != "a.txt" {
		t.Fatalf("unexpected conflict path: %s", conflicts[0].Path)
	}
}
