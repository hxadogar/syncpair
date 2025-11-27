package remote

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"github.com/hxadogar/syncpair/manifest"
	"github.com/hxadogar/syncpair/scanner"
)

type Request struct {
	Action string `json:"action"`
}

type Snapshot struct {
	Root      string                    `json:"root"`
	Timestamp time.Time                 `json:"timestamp"`
	Files     map[string]manifest.Entry `json:"files"`
}

type Response struct {
	OK       bool      `json:"ok"`
	Error    string    `json:"error,omitempty"`
	Snapshot *Snapshot `json:"snapshot,omitempty"`
}

func Serve(addr, root string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return ServeListener(listener, root)
}

func ServeListener(listener net.Listener, root string) error {
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				continue
			}
			return err
		}
		go handleConn(conn, root)
	}
}

func FetchSnapshot(addr string) (*Snapshot, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if err := json.NewEncoder(conn).Encode(Request{Action: "snapshot"}); err != nil {
		return nil, err
	}

	var response Response
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		return nil, err
	}
	if !response.OK {
		return nil, fmt.Errorf("%s", response.Error)
	}
	return response.Snapshot, nil
}

func handleConn(conn net.Conn, root string) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	var request Request
	if err := json.NewDecoder(reader).Decode(&request); err != nil {
		_ = json.NewEncoder(conn).Encode(Response{OK: false, Error: err.Error()})
		return
	}

	switch request.Action {
	case "snapshot":
		files, err := scanner.ScanDir(root)
		if err != nil {
			_ = json.NewEncoder(conn).Encode(Response{OK: false, Error: err.Error()})
			return
		}
		_ = json.NewEncoder(conn).Encode(Response{
			OK: true,
			Snapshot: &Snapshot{
				Root:      root,
				Timestamp: time.Now().UTC(),
				Files:     files,
			},
		})
	default:
		_ = json.NewEncoder(conn).Encode(Response{OK: false, Error: "unknown action"})
	}
}
