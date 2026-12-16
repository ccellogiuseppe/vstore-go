package main

import "testing"

func TestQueryBreaksScoreTiesByID(t *testing.T) {
	store := &Store{Entries: map[string]Entry{}}
	for _, id := range []string{"zulu", "alpha"} {
		if err := store.Put(id, []float64{1, 0}); err != nil {
			t.Fatal(err)
		}
	}
	matches, err := store.Query([]float64{1, 0}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 || matches[0].ID != "alpha" || matches[1].ID != "zulu" {
		t.Fatalf("unexpected order: %#v", matches)
	}
}
