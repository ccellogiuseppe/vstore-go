package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
)

const maxDimensions = 4096

// Store is a JSON-backed collection of named float vectors.
type Store struct {
	Path    string           `json:"-"`
	Entries map[string]Entry `json:"entries"`
}

// Entry is one vector and its identifier.
type Entry struct {
	ID     string    `json:"id"`
	Vector []float64 `json:"vector"`
}

// Match is one cosine query result.
type Match struct {
	ID    string  `json:"id"`
	Score float64 `json:"score"`
}

// LoadStore reads path or returns an empty store when the file is absent.
func LoadStore(path string) (*Store, error) {
	s := &Store{Path: path, Entries: map[string]Entry{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read store: %w", err)
	}
	if len(data) == 0 {
		return s, nil
	}
	var disk struct {
		Entries map[string]Entry `json:"entries"`
	}
	if err := json.Unmarshal(data, &disk); err != nil {
		return nil, fmt.Errorf("parse store: %w", err)
	}
	if disk.Entries != nil {
		s.Entries = disk.Entries
	}
	for id, entry := range s.Entries {
		if entry.ID == "" {
			entry.ID = id
		}
		if entry.ID != id {
			return nil, fmt.Errorf("entry key %q does not match id %q", id, entry.ID)
		}
		if err := validateVector(entry.Vector); err != nil {
			return nil, fmt.Errorf("entry %q: %w", id, err)
		}
		s.Entries[id] = entry
	}
	return s, nil
}

// Save writes the store atomically using a temporary file.
func (s *Store) Save() error {
	if s.Entries == nil {
		s.Entries = map[string]Entry{}
	}
	dir := filepath.Dir(s.Path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create store directory: %w", err)
	}
	payload := struct {
		Entries map[string]Entry `json:"entries"`
	}{Entries: s.Entries}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("encode store: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".vstore-*.json")
	if err != nil {
		return fmt.Errorf("create temp store: %w", err)
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write store: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close store: %w", err)
	}
	if err := os.Rename(name, s.Path); err != nil {
		return fmt.Errorf("replace store: %w", err)
	}
	return nil
}

// Put adds or replaces one vector.
func (s *Store) Put(id string, vector []float64) error {
	if id == "" {
		return errors.New("id is required")
	}
	if err := validateVector(vector); err != nil {
		return err
	}
	if s.Entries == nil {
		s.Entries = map[string]Entry{}
	}
	s.Entries[id] = Entry{ID: id, Vector: append([]float64(nil), vector...)}
	return nil
}

// Query returns the top k entries by cosine similarity.
func (s *Store) Query(vector []float64, k int) ([]Match, error) {
	if k <= 0 {
		return nil, errors.New("k must be positive")
	}
	if err := validateVector(vector); err != nil {
		return nil, err
	}
	matches := make([]Match, 0, len(s.Entries))
	for id, entry := range s.Entries {
		if len(entry.Vector) != len(vector) {
			continue
		}
		matches = append(matches, Match{ID: id, Score: cosine(vector, entry.Vector)})
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score == matches[j].Score {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].Score > matches[j].Score
	})
	if len(matches) > k {
		matches = matches[:k]
	}
	return matches, nil
}

// IDs returns stored identifiers in sorted order.
func (s *Store) IDs() []string {
	ids := make([]string, 0, len(s.Entries))
	for id := range s.Entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func cosine(a, b []float64) float64 {
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func validateVector(vector []float64) error {
	if len(vector) == 0 {
		return errors.New("vector is empty")
	}
	if len(vector) > maxDimensions {
		return fmt.Errorf("vector has %d dimensions; max %d", len(vector), maxDimensions)
	}
	var norm float64
	for i, value := range vector {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("dimension %d is not finite", i)
		}
		norm += value * value
	}
	if norm == 0 {
		return errors.New("vector norm is zero")
	}
	return nil
}
