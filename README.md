# syncpair

A bidirectional directory synchronization tool with conflict detection, written in Go.

`syncpair` compares two directories using content hashing, detects changes on both sides, identifies conflicts when the same file was modified in both directories, and syncs the rest. It also includes a small TCP snapshot server for remote inspection.

## Features

- Bidirectional sync between two local directories
- Content-based change detection using SHA-256
- Conflict detection with `skip`, `use-source`, `use-target`, and `keep-both`
- Dry-run mode for previewing actions
- `.syncpairignore` support for excluding files and directories
- Local manifest tracking in `.syncpair/manifest.json`
- TCP snapshot mode for remote status checks
- JSON output for automation

## Build

```bash
go build -o syncpair .
```

## Usage

### Sync two directories

```bash
syncpair sync --source ./left --target ./right
```

### Preview changes

```bash
syncpair sync --source ./left --target ./right --dry-run
```

### Choose a conflict strategy

```bash
syncpair sync --source ./left --target ./right --on-conflict keep-both
```

### Check local status

```bash
syncpair status --dir ./left
```

### Run the snapshot server

```bash
syncpair serve --dir /data --addr :9847
```

### Query a remote snapshot server

```bash
syncpair status --remote 127.0.0.1:9847
```

### Sample ignore file

See [`examples/.syncpairignore`](examples/.syncpairignore) for a small ignore file you can adapt.

## How it works

1. Recursively scan both directories and hash files.
2. Load the last saved manifest from each side.
3. Compute per-side diffs against the saved state.
4. Detect paths changed on both sides.
5. Apply non-conflicting copies and deletions.
6. Resolve conflicts using the selected strategy.
7. Save fresh manifests on both sides.

## Tests

```bash
GOCACHE=/tmp/gocache-syncpair go test ./...
```

## Project structure

```text
.
├── main.go
├── hasher/
├── scanner/
├── manifest/
├── diff/
├── conflict/
├── engine/
└── remote/
```

## Notes

Remote sync is intentionally scoped to snapshot/status support in this version. The local sync path is the fully implemented and tested workflow.
