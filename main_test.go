package main

import (
	"testing"

	"github.com/hxadogar/syncpair/conflict"
)

func TestValidConflictStrategy(t *testing.T) {
	valid := []conflict.Strategy{
		conflict.Skip,
		conflict.UseSource,
		conflict.UseTarget,
		conflict.KeepBoth,
	}
	for _, strategy := range valid {
		if !validConflictStrategy(strategy) {
			t.Fatalf("expected %s to be valid", strategy)
		}
	}

	if validConflictStrategy(conflict.Strategy("overwrite")) {
		t.Fatalf("expected unknown strategy to be invalid")
	}
}
