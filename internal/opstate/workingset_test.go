package opstate

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"mempro/internal/atomicfile"
)

func workingSetPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "working-set.json")
}

func TestSaveLoadWorkingSetRoundTrip(t *testing.T) {
	path := workingSetPath(t)

	active := []string{"thr_1", "thr_3"}
	dormant := []string{"thr_2"}
	if err := SaveWorkingSet(path, atomicfile.Write, active, dormant); err != nil {
		t.Fatalf("SaveWorkingSet: %v", err)
	}

	gotActive, gotDormant, err := LoadWorkingSet(path)
	if err != nil {
		t.Fatalf("LoadWorkingSet: %v", err)
	}
	if !reflect.DeepEqual(gotActive, active) {
		t.Errorf("active: got %v, want %v", gotActive, active)
	}
	if !reflect.DeepEqual(gotDormant, dormant) {
		t.Errorf("dormant: got %v, want %v", gotDormant, dormant)
	}
}

func TestLoadWorkingSetMissing(t *testing.T) {
	active, dormant, err := LoadWorkingSet(workingSetPath(t))
	if err != nil {
		t.Fatalf("LoadWorkingSet: %v", err)
	}
	if active != nil || dormant != nil {
		t.Errorf("expected (nil, nil) for missing file, got (%v, %v)", active, dormant)
	}
}

func TestLoadWorkingSetMalformed(t *testing.T) {
	path := workingSetPath(t)
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatalf("write malformed: %v", err)
	}
	if _, _, err := LoadWorkingSet(path); err == nil {
		t.Fatal("expected error for malformed file, got nil")
	}
}

func TestSaveWorkingSetRejectsEmptyPath(t *testing.T) {
	if err := SaveWorkingSet("", atomicfile.Write, nil, nil); err == nil {
		t.Fatal("expected error for empty path, got nil")
	}
}
