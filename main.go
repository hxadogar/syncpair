package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/hxadogar/syncpair/conflict"
	"github.com/hxadogar/syncpair/diff"
	"github.com/hxadogar/syncpair/engine"
	"github.com/hxadogar/syncpair/manifest"
	"github.com/hxadogar/syncpair/remote"
	"github.com/hxadogar/syncpair/scanner"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "sync":
		err = runSync(os.Args[2:])
	case "status":
		err = runStatus(os.Args[2:])
	case "serve":
		err = runServe(os.Args[2:])
	default:
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func runSync(args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	source := fs.String("source", "", "source directory")
	target := fs.String("target", "", "target directory")
	dryRun := fs.Bool("dry-run", false, "preview changes without writing")
	onConflict := fs.String("on-conflict", string(conflict.Skip), "skip|use-source|use-target|keep-both")
	jsonOutput := fs.Bool("json", false, "print machine-readable result")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *source == "" || *target == "" {
		return fmt.Errorf("both --source and --target are required")
	}
	if !validConflictStrategy(conflict.Strategy(*onConflict)) {
		return fmt.Errorf("invalid --on-conflict value: %s", *onConflict)
	}

	result, err := engine.Sync(engine.Config{
		SourceDir:  *source,
		TargetDir:  *target,
		DryRun:     *dryRun,
		OnConflict: conflict.Strategy(*onConflict),
	})
	if err != nil {
		return err
	}

	if *jsonOutput {
		return json.NewEncoder(os.Stdout).Encode(result)
	}

	for _, action := range result.Actions {
		if action.Kind == "" {
			continue
		}
		fmt.Printf("%s %s\n", action.Kind, action.Path)
	}
	if len(result.Conflicts) > 0 {
		fmt.Printf("conflicts: %d\n", len(result.Conflicts))
	}
	return nil
}

func runStatus(args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	dir := fs.String("dir", "", "directory to inspect")
	remoteAddr := fs.String("remote", "", "remote syncpair server")
	jsonOutput := fs.Bool("json", false, "print machine-readable result")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *remoteAddr != "" {
		snapshot, err := remote.FetchSnapshot(*remoteAddr)
		if err != nil {
			return err
		}
		if *jsonOutput {
			return json.NewEncoder(os.Stdout).Encode(snapshot)
		}
		fmt.Printf("remote: %s\nfiles: %d\n", snapshot.Root, len(snapshot.Files))
		return nil
	}

	if *dir == "" {
		return fmt.Errorf("either --dir or --remote is required")
	}

	current, err := scanner.ScanDir(*dir)
	if err != nil {
		return err
	}
	saved, err := manifest.Load(*dir)
	if err != nil {
		return err
	}
	changes := diff.Between(saved.FileStates, current)
	summary := summarizeChanges(changes)

	if *jsonOutput {
		payload := map[string]any{
			"dir":          *dir,
			"saved_at":     saved.SavedAt,
			"last_peer":    saved.LastPeer,
			"file_count":   len(current),
			"change_count": len(changes),
			"changes":      changes,
		}
		return json.NewEncoder(os.Stdout).Encode(payload)
	}

	fmt.Printf("dir: %s\nfiles: %d\nadded: %d\nmodified: %d\ndeleted: %d\n",
		*dir, len(current), summary[diff.Added], summary[diff.Modified], summary[diff.Deleted])
	return nil
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	dir := fs.String("dir", "", "directory to serve")
	addr := fs.String("addr", ":9847", "listen address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dir == "" {
		return fmt.Errorf("--dir is required")
	}
	return remote.Serve(*addr, *dir)
}

func summarizeChanges(changes []diff.Change) map[diff.Kind]int {
	summary := map[diff.Kind]int{
		diff.Added:    0,
		diff.Modified: 0,
		diff.Deleted:  0,
	}
	for _, change := range changes {
		summary[change.Kind]++
	}
	return summary
}

func printUsage() {
	fmt.Println("syncpair <sync|status|serve> [flags]")
}

func validConflictStrategy(strategy conflict.Strategy) bool {
	switch strategy {
	case conflict.Skip, conflict.UseSource, conflict.UseTarget, conflict.KeepBoth:
		return true
	default:
		return false
	}
}
