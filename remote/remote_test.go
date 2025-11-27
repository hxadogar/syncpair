package remote

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestFetchSnapshot(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "hello.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	server, client := net.Pipe()
	defer client.Close()

	go handleConn(server, root)

	if err := json.NewEncoder(client).Encode(Request{Action: "snapshot"}); err != nil {
		t.Fatalf("request encode failed: %v", err)
	}

	var response Response
	if err := json.NewDecoder(client).Decode(&response); err != nil {
		t.Fatalf("response decode failed: %v", err)
	}
	if !response.OK || response.Snapshot == nil {
		t.Fatalf("unexpected response: %+v", response)
	}
	if _, ok := response.Snapshot.Files["hello.txt"]; !ok {
		t.Fatalf("expected snapshot to include hello.txt")
	}
}
