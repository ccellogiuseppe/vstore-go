package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
)

const usage = `usage:
  vstore [--db path] put <id> <vector.json>
  vstore [--db path] query <vector.json> [-k n]
  vstore [--db path] list
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "vstore:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	if args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Print(usage)
		return nil
	}
	db, rest, err := parseDB(args)
	if err != nil {
		return err
	}
	if len(rest) == 0 {
		return errors.New("missing command")
	}
	switch rest[0] {
	case "put":
		return runPut(db, rest)
	case "query":
		return runQuery(db, rest)
	case "list":
		return runList(db, rest)
	default:
		return fmt.Errorf("unknown command %q", rest[0])
	}
}

func parseDB(args []string) (string, []string, error) {
	db := "vstore.json"
	if len(args) > 0 && (args[0] == "--db" || args[0] == "-db") {
		if len(args) < 2 {
			return "", nil, errors.New("--db requires a path")
		}
		db = args[1]
		args = args[2:]
	}
	return db, args, nil
}

func runPut(db string, args []string) error {
	if len(args) != 3 {
		return errors.New("put requires <id> <vector.json>")
	}
	vector, err := readVector(args[2])
	if err != nil {
		return err
	}
	store, err := LoadStore(db)
	if err != nil {
		return err
	}
	if err := store.Put(args[1], vector); err != nil {
		return err
	}
	if err := store.Save(); err != nil {
		return err
	}
	fmt.Printf("stored %s (%d dims)\n", args[1], len(vector))
	return nil
}

func runQuery(db string, args []string) error {
	if len(args) < 2 {
		return errors.New("query requires <vector.json> [-k n]")
	}
	vector, err := readVector(args[1])
	if err != nil {
		return err
	}
	k := 5
	if len(args) > 2 {
		if len(args) != 4 || args[2] != "-k" {
			return errors.New("query accepts only -k <n>")
		}
		parsed, err := strconv.Atoi(args[3])
		if err != nil || parsed <= 0 {
			return errors.New("-k must be a positive integer")
		}
		k = parsed
	}
	store, err := LoadStore(db)
	if err != nil {
		return err
	}
	matches, err := store.Query(vector, k)
	if err != nil {
		return err
	}
	for _, match := range matches {
		fmt.Printf("%.6f\t%s\n", match.Score, match.ID)
	}
	return nil
}

func runList(db string, args []string) error {
	if len(args) != 1 {
		return errors.New("list takes no arguments")
	}
	store, err := LoadStore(db)
	if err != nil {
		return err
	}
	for _, id := range store.IDs() {
		fmt.Println(id)
	}
	return nil
}

func readVector(path string) ([]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read vector: %w", err)
	}
	var vector []float64
	if err := json.Unmarshal(data, &vector); err != nil {
		return nil, fmt.Errorf("parse vector: %w", err)
	}
	if err := validateVector(vector); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return vector, nil
}
