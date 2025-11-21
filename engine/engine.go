package engine

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/hxadogar/syncpair/conflict"
	"github.com/hxadogar/syncpair/diff"
	"github.com/hxadogar/syncpair/manifest"
	"github.com/hxadogar/syncpair/scanner"
)

type Config struct {
	SourceDir  string
	TargetDir  string
	DryRun     bool
	OnConflict conflict.Strategy
}

type Action struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	From   string `json:"from,omitempty"`
	To     string `json:"to,omitempty"`
	Detail string `json:"detail,omitempty"`
}

type Result struct {
	Actions   []Action            `json:"actions"`
	Conflicts []conflict.Conflict `json:"conflicts"`
}

func Sync(cfg Config) (*Result, error) {
	sourceState, err := scanner.ScanDir(cfg.SourceDir)
	if err != nil {
		return nil, err
	}
	targetState, err := scanner.ScanDir(cfg.TargetDir)
	if err != nil {
		return nil, err
	}

	sourceManifest, err := manifest.Load(cfg.SourceDir)
	if err != nil {
		return nil, err
	}
	targetManifest, err := manifest.Load(cfg.TargetDir)
	if err != nil {
		return nil, err
	}

	sourceChanges := diff.Between(sourceManifest.FileStates, sourceState)
	targetChanges := diff.Between(targetManifest.FileStates, targetState)
	conflicts := conflict.Detect(sourceChanges, targetChanges)
	conflictPaths := make(map[string]conflict.Conflict, len(conflicts))
	for _, item := range conflicts {
		conflictPaths[item.Path] = item
	}

	actions := make([]Action, 0)
	for _, change := range sourceChanges {
		if item, ok := conflictPaths[change.Path]; ok {
			applied, err := resolveConflict(cfg, item)
			if err != nil {
				return nil, err
			}
			actions = append(actions, applied...)
			delete(conflictPaths, change.Path)
			continue
		}

		applied, err := applyChange(cfg, change, cfg.SourceDir, cfg.TargetDir, sourceState)
		if err != nil {
			return nil, err
		}
		actions = append(actions, applied...)
	}

	for _, change := range targetChanges {
		if _, ok := conflictPaths[change.Path]; ok {
			continue
		}
		if containsPath(sourceChanges, change.Path) {
			continue
		}

		applied, err := applyChange(cfg, change, cfg.TargetDir, cfg.SourceDir, targetState)
		if err != nil {
			return nil, err
		}
		actions = append(actions, applied...)
	}

	if !cfg.DryRun {
		sourceState, err = scanner.ScanDir(cfg.SourceDir)
		if err != nil {
			return nil, err
		}
		targetState, err = scanner.ScanDir(cfg.TargetDir)
		if err != nil {
			return nil, err
		}
		if err := manifest.Save(cfg.SourceDir, cfg.TargetDir, sourceState); err != nil {
			return nil, err
		}
		if err := manifest.Save(cfg.TargetDir, cfg.SourceDir, targetState); err != nil {
			return nil, err
		}
	}

	sort.Slice(actions, func(i, j int) bool {
		if actions[i].Path == actions[j].Path {
			return actions[i].Kind < actions[j].Kind
		}
		return actions[i].Path < actions[j].Path
	})

	return &Result{
		Actions:   actions,
		Conflicts: conflicts,
	}, nil
}

func resolveConflict(cfg Config, item conflict.Conflict) ([]Action, error) {
	switch cfg.OnConflict {
	case conflict.UseSource:
		return applyChange(cfg, item.SourceChange, cfg.SourceDir, cfg.TargetDir, nil)
	case conflict.UseTarget:
		return applyChange(cfg, item.TargetChange, cfg.TargetDir, cfg.SourceDir, nil)
	case conflict.KeepBoth:
		if item.SourceChange.Current == nil || item.TargetChange.Current == nil {
			return []Action{{
				Path:   item.Path,
				Kind:   "skip-conflict",
				Detail: "keep-both only applies when both sides still have a file",
			}}, nil
		}
		renamed := withSuffix(item.Path, ".target")
		if cfg.DryRun {
			return []Action{{
				Path:   item.Path,
				Kind:   "keep-both",
				From:   cfg.TargetDir,
				To:     filepath.Join(cfg.SourceDir, renamed),
				Detail: "would preserve both versions",
			}}, nil
		}

		src := filepath.Join(cfg.TargetDir, item.Path)
		dst := filepath.Join(cfg.SourceDir, renamed)
		if err := copyFile(src, dst, item.TargetChange.Current.Mode); err != nil {
			return nil, err
		}
		return []Action{{
			Path:   item.Path,
			Kind:   "keep-both",
			From:   src,
			To:     dst,
			Detail: "copied target version alongside source version",
		}}, nil
	default:
		return []Action{{
			Path:   item.Path,
			Kind:   "skip-conflict",
			Detail: "conflict detected on both sides",
		}}, nil
	}
}

func applyChange(cfg Config, change diff.Change, fromDir, toDir string, current map[string]manifest.Entry) ([]Action, error) {
	switch change.Kind {
	case diff.Added, diff.Modified:
		if change.Current == nil {
			return nil, fmt.Errorf("missing current entry for %s", change.Path)
		}
		action := Action{
			Path: change.Path,
			Kind: string(change.Kind),
			From: filepath.Join(fromDir, change.Path),
			To:   filepath.Join(toDir, change.Path),
		}
		if cfg.DryRun {
			action.Detail = "dry-run"
			return []Action{action}, nil
		}
		if err := copyFile(action.From, action.To, change.Current.Mode); err != nil {
			return nil, err
		}
		return []Action{action}, nil
	case diff.Deleted:
		action := Action{
			Path: change.Path,
			Kind: string(change.Kind),
			To:   filepath.Join(toDir, change.Path),
		}
		if current != nil {
			if _, ok := current[change.Path]; !ok {
				return nil, nil
			}
		}
		if cfg.DryRun {
			action.Detail = "dry-run"
			return []Action{action}, nil
		}
		if err := os.Remove(filepath.Join(toDir, change.Path)); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		return []Action{action}, nil
	default:
		return nil, nil
	}
}

func containsPath(changes []diff.Change, path string) bool {
	for _, change := range changes {
		if change.Path == path {
			return true
		}
	}
	return false
}

func copyFile(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	input, err := os.Open(src)
	if err != nil {
		return err
	}
	defer input.Close()

	output, err := os.Create(dst)
	if err != nil {
		return err
	}

	if _, err := io.Copy(output, input); err != nil {
		output.Close()
		return err
	}
	if err := output.Close(); err != nil {
		return err
	}

	return os.Chmod(dst, mode)
}

func withSuffix(path, suffix string) string {
	ext := filepath.Ext(path)
	base := path[:len(path)-len(ext)]
	if ext == "" {
		return path + suffix
	}
	return base + suffix + ext
}
