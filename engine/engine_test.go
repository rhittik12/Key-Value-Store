package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetGetDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")

	e, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	defer e.Close()

	if err := e.Set("x", "1"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	value, ok := e.Get("x")
	if !ok || value != "1" {
		t.Fatalf("expected x=1, got value=%q ok=%v", value, ok)
	}

	if err := e.Delete("x"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if _, ok := e.Get("x"); ok {
		t.Errorf("expected x to be gone after Delete")
	}
}

func TestCrashRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wal.log")

	e1, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	defer e1.Close()
	
	e1.Set("a", "1")
	e1.Set("b", "2")
	e1.Delete("a")

	e2, err := Load(path)
	if err != nil {
		t.Fatalf("second Load failed: %v", err)
	}
	defer e2.Close()

	if _, ok := e2.Get("a"); ok {
		t.Errorf("expected a to be deleted after recovery")
	}

	value, ok := e2.Get("b")
	if !ok || value != "2" {
		t.Fatalf("expected b=2 after recovery, got value=%q ok=%v", value, ok)
	}
}

func TestLoadCorruptedWAL(t *testing.T) {
	corrupted := filepath.Join(t.TempDir(), "corrupted.log")

	data := []byte(`{"op":"SET","key":"x","value":"1"}` + "\n" + `{"op":"WIPE","key":"x"}` + "\n")
	if err := os.WriteFile(corrupted, data, 0644); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	_, err := Load(corrupted)
	if err == nil {
		t.Fatal("expected an error loading a WAL with an unknown Op, got nil")
	}
}