package diff

import (
	"testing"

	"github.com/hxadogar/syncpair/manifest"
)

func TestBetween(t *testing.T) {
	prev := map[string]manifest.Entry{
		"shared.txt":  {Path: "shared.txt", Hash: "a"},
		"deleted.txt": {Path: "deleted.txt", Hash: "b"},
	}
	curr := map[string]manifest.Entry{
		"shared.txt": {Path: "shared.txt", Hash: "c"},
		"added.txt":  {Path: "added.txt", Hash: "d"},
	}

	changes := Between(prev, curr)
	if len(changes) != 3 {
		t.Fatalf("expected 3 changes, got %d", len(changes))
	}

	if changes[0].Path != "added.txt" || changes[0].Kind != Added {
		t.Fatalf("unexpected first change: %+v", changes[0])
	}
	if changes[1].Path != "deleted.txt" || changes[1].Kind != Deleted {
		t.Fatalf("unexpected second change: %+v", changes[1])
	}
	if changes[2].Path != "shared.txt" || changes[2].Kind != Modified {
		t.Fatalf("unexpected third change: %+v", changes[2])
	}
}
