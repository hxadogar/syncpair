package diff

import (
	"sort"

	"github.com/hxadogar/syncpair/manifest"
)

type Kind string

const (
	Added    Kind = "added"
	Modified Kind = "modified"
	Deleted  Kind = "deleted"
)

type Change struct {
	Path     string
	Kind     Kind
	Previous *manifest.Entry
	Current  *manifest.Entry
}

func Between(previous, current map[string]manifest.Entry) []Change {
	paths := make(map[string]struct{}, len(previous)+len(current))
	for path := range previous {
		paths[path] = struct{}{}
	}
	for path := range current {
		paths[path] = struct{}{}
	}

	changes := make([]Change, 0, len(paths))
	for path := range paths {
		prev, hasPrev := previous[path]
		curr, hasCurr := current[path]

		switch {
		case !hasPrev && hasCurr:
			currCopy := curr
			changes = append(changes, Change{Path: path, Kind: Added, Current: &currCopy})
		case hasPrev && !hasCurr:
			prevCopy := prev
			changes = append(changes, Change{Path: path, Kind: Deleted, Previous: &prevCopy})
		case hasPrev && hasCurr && prev.Hash != curr.Hash:
			prevCopy := prev
			currCopy := curr
			changes = append(changes, Change{Path: path, Kind: Modified, Previous: &prevCopy, Current: &currCopy})
		}
	}

	sort.Slice(changes, func(i, j int) bool {
		return changes[i].Path < changes[j].Path
	})

	return changes
}
