package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestPutLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vectors.json")
	store, err := LoadStore(path)
	if err != nil {
		t.Fatalf("load empty store: %v", err)
	}
	if err := store.Put("hook-1", []float64{1, 0, 0}); err != nil {
		t.Fatalf("put: %v", err)
	}
	if err := store.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := LoadStore(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	entry, ok := loaded.Entries["hook-1"]
	if !ok {
		t.Fatal("missing entry after reload")
	}
	if len(entry.Vector) != 3 || entry.Vector[0] != 1 {
		t.Fatalf("unexpected vector: %#v", entry.Vector)
	}
}

func TestQueryOrdersByCosine(t *testing.T) {
	store := &Store{Entries: map[string]Entry{}}
	vectors := map[string][]float64{
		"alpha": {1, 0},
		"beta":  {0, 1},
		"gamma": {1, 1},
	}
	for id, vector := range vectors {
		if err := store.Put(id, vector); err != nil {
			t.Fatalf("put %s: %v", id, err)
		}
	}
	matches, err := store.Query([]float64{2, 0}, 2)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("got %d matches, want 2", len(matches))
	}
	if matches[0].ID != "alpha" || matches[1].ID != "gamma" {
		t.Fatalf("unexpected order: %#v", matches)
	}
	if math.Abs(matches[0].Score-1) > 1e-9 {
		t.Fatalf("unexpected top score: %v", matches[0].Score)
	}
}

func TestQueryRejectsZeroVector(t *testing.T) {
	store := &Store{Entries: map[string]Entry{}}
	if _, err := store.Query([]float64{0, 0}, 1); err == nil {
		t.Fatal("expected zero vector error")
	}
}

func TestValidateVectorRejectsNaN(t *testing.T) {
	if err := validateVector([]float64{1, math.NaN()}); err == nil {
		t.Fatal("expected non-finite error")
	}
}

func TestSaveCreatesParentDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "vectors.json")
	store := &Store{Path: path, Entries: map[string]Entry{}}
	if err := store.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("stat saved store: %v", err)
	}
}
