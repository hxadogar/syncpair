package conflict

import (
	"github.com/hxadogar/syncpair/diff"
)

type Strategy string

const (
	Skip      Strategy = "skip"
	UseSource Strategy = "use-source"
	UseTarget Strategy = "use-target"
	KeepBoth  Strategy = "keep-both"
)

type Conflict struct {
	Path         string
	SourceChange diff.Change
	TargetChange diff.Change
}

func Detect(sourceChanges, targetChanges []diff.Change) []Conflict {
	targetByPath := make(map[string]diff.Change, len(targetChanges))
	for _, change := range targetChanges {
		targetByPath[change.Path] = change
	}

	conflicts := make([]Conflict, 0)
	for _, sourceChange := range sourceChanges {
		targetChange, ok := targetByPath[sourceChange.Path]
		if !ok {
			continue
		}

		if sameOutcome(sourceChange, targetChange) {
			continue
		}

		conflicts = append(conflicts, Conflict{
			Path:         sourceChange.Path,
			SourceChange: sourceChange,
			TargetChange: targetChange,
		})
	}

	return conflicts
}

func sameOutcome(sourceChange, targetChange diff.Change) bool {
	switch {
	case sourceChange.Current != nil && targetChange.Current != nil:
		return sourceChange.Current.Hash == targetChange.Current.Hash
	case sourceChange.Current == nil && targetChange.Current == nil:
		return true
	default:
		return false
	}
}
