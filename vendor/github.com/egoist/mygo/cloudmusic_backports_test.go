package mygo

import (
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A later instance's message is accepted even while it keeps its connection open.
func TestReadSecondInstanceWithoutEOF(t *testing.T) {
	first, next := net.Pipe()
	defer first.Close()
	defer next.Close()
	if err := next.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	result := make(chan secondInstanceMessage, 1)
	go func() {
		msg, _ := readSecondInstance(first)
		result <- msg
	}()
	if _, err := io.WriteString(next, `{"workingDir":"/work"}`); err != nil {
		t.Fatal(err)
	}
	var ack [1]byte
	if _, err := io.ReadFull(next, ack[:]); err != nil {
		t.Fatalf("reading acknowledgement with connection open: %v", err)
	}
	if msg := <-result; ack[0] != 1 || msg.WorkingDir != "/work" {
		t.Fatalf("acknowledgement %v, message %+v", ack, msg)
	}
}

// A portable build with no update configuration keeps neighbouring files.
func TestCleanUpdateLeftoversKeepsFilesWithUpdatesDisabled(t *testing.T) {
	dir := t.TempDir()
	feed, key, exe := packageUpdateFeed, packageUpdateKey, startExe
	t.Cleanup(func() { packageUpdateFeed, packageUpdateKey, startExe = feed, key, exe })
	packageUpdateFeed, packageUpdateKey, startExe = "", "", filepath.Join(dir, "app")
	folder := filepath.Join(dir, ".folder.old-1234")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(dir, ".notes.old-backup"), filepath.Join(folder, "notes.txt")} {
		if err := os.WriteFile(path, []byte("keep"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cleanUpdateLeftovers()
	for _, path := range []string{filepath.Join(dir, ".notes.old-backup"), filepath.Join(folder, "notes.txt")} {
		if data, err := os.ReadFile(path); err != nil || string(data) != "keep" {
			t.Errorf("neighbour %s: got %q, %v", path, data, err)
		}
	}
}
