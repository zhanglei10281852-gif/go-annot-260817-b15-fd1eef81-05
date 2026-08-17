package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoad(t *testing.T) {
	dir := t.TempDir()
	st, err := New(dir)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	data := map[string]int{"a": 1, "b": 2}
	if err := st.Save("test_step", data); err != nil {
		t.Fatalf("Save: %v", err)
	}

	var loaded map[string]int
	if err := st.Load("test_step", &loaded); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded["a"] != 1 || loaded["b"] != 2 {
		t.Errorf("loaded data mismatch: %+v", loaded)
	}
}

func TestHas(t *testing.T) {
	dir := t.TempDir()
	st, _ := New(dir)

	if st.Has("nonexistent") {
		t.Error("Has should be false for nonexistent step")
	}

	st.Save("step1", map[string]string{"k": "v"})
	if !st.Has("step1") {
		t.Error("Has should be true after Save")
	}
}

func TestClean(t *testing.T) {
	dir := t.TempDir()
	st, _ := New(dir)

	st.Save("step1", "data1")
	st.Save("step2", "data2")

	if err := st.Clean(); err != nil {
		t.Fatalf("Clean: %v", err)
	}

	if st.Has("step1") || st.Has("step2") {
		t.Error("Clean should remove all checkpoints")
	}
}

func TestAtomicWriteNoTempLeft(t *testing.T) {
	dir := t.TempDir()
	st, _ := New(dir)

	st.Save("step1", "data")

	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".tmp" {
			t.Errorf("temp file left behind: %s", e.Name())
		}
	}
}

func TestCorruptCheckpointIgnored(t *testing.T) {
	dir := t.TempDir()
	st, _ := New(dir)

	// Write a corrupt checkpoint file directly
	path := filepath.Join(dir, "checkpoint_corrupt.json")
	os.WriteFile(path, []byte("{invalid json"), 0o644)

	var target string
	err := st.Load("corrupt", &target)
	if err == nil {
		t.Error("Load should fail for corrupt checkpoint")
	}
}

func TestSteps(t *testing.T) {
	dir := t.TempDir()
	st, _ := New(dir)

	st.Save("02_validated", "v")
	st.Save("01_parsed", "p")
	st.Save("03_configured", "c")

	steps, err := st.Steps()
	if err != nil {
		t.Fatalf("Steps: %v", err)
	}
	if len(steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(steps))
	}
}

func TestEmptyDir(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Error("New with empty path should return error")
	}
}
