package manifest

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const (
	DirName  = ".syncpair"
	FileName = "manifest.json"
)

type Entry struct {
	Path    string      `json:"path"`
	Hash    string      `json:"hash"`
	Size    int64       `json:"size"`
	Mode    fs.FileMode `json:"mode"`
	ModTime time.Time   `json:"mod_time"`
}

type Manifest struct {
	Root       string           `json:"root"`
	SavedAt    time.Time        `json:"saved_at"`
	LastPeer   string           `json:"last_peer,omitempty"`
	FileStates map[string]Entry `json:"file_states"`
}

func Load(root string) (*Manifest, error) {
	path := filepath.Join(root, DirName, FileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Manifest{
				Root:       root,
				FileStates: make(map[string]Entry),
			}, nil
		}
		return nil, err
	}

	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	if manifest.FileStates == nil {
		manifest.FileStates = make(map[string]Entry)
	}
	manifest.Root = root
	return &manifest, nil
}

func Save(root, peer string, fileStates map[string]Entry) error {
	state := &Manifest{
		Root:       root,
		SavedAt:    time.Now().UTC(),
		LastPeer:   peer,
		FileStates: fileStates,
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Join(root, DirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, FileName), data, 0o644)
}
