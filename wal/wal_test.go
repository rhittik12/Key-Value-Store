package wal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAndReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")

	w, err := Open(path)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	entries := []Entry{
		{Op: "SET", Key: "x", Value: "1"},
		{Op: "SET", Key: "y", Value: "hello world"},
		{Op: "DEL", Key: "x"},
	}

	for _, e := range entries {
		if err := w.Write(e); err != nil {
			t.Fatalf("Write failed for %+v: %v", e, err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	got, err := Replay(path)
	if err != nil {
		t.Fatalf("Replay failed: %v", err)
	}

	if len(got) != len(entries) {
		t.Fatalf("expected %d entries, got %d: %+v", len(entries), len(got), got)
	}

	for i, want := range entries {
		if got[i] != want {
			t.Errorf("entry %d: expected %+v, got %+v", i, want, got[i])
		}
	}
}

func TestReplayEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.log")

	w, err := Open(path)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	w.Close()

	got, err := Replay(path)
	if err != nil {
		t.Fatalf("Replay failed on empty file: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected 0 entries from empty WAL, got %d", len(got))
	}
}

func TestReplayNonexistentFile(t *testing.T) {
	_, err := Replay(filepath.Join(t.TempDir(), "does-not-exist.log"))
	if err == nil {
		t.Fatal("expected an error replaying a nonexistent file, got nil")
	}
	if !os.IsNotExist(err) {
		t.Errorf("expected a not-exist error, got: %v", err)
	}
}

func TestAppendAcrossReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")

	w1, _ := Open(path)
	w1.Write(Entry{Op: "SET", Key: "a", Value: "1"})
	w1.Close()

	w2, _ := Open(path)
	w2.Write(Entry{Op: "SET", Key: "b", Value: "2"})
	w2.Close()

	got, err := Replay(path)
	if err != nil {
		t.Fatalf("Replay failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 entries across both sessions, got %d: %+v", len(got), got)
	}
}
