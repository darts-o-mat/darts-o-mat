// Command migrations runs Ant's developer tools against the server's models.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/sj14/darts-o-mat/internal/server/store"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./internal/server/store/cmd/migrations <sqlite|postgres> <ant command> [args]")
		os.Exit(2)
	}
	engine := os.Args[1]
	if engine != "sqlite" && engine != "postgres" {
		fmt.Fprintf(os.Stderr, "Unknown database dialect %q\n", engine)
		os.Exit(2)
	}
	var folder string
	if os.Args[2] == "diff" {
		tag, err := exec.Command("git", "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*").Output()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Cannot determine the latest release tag for migrations:", err)
			os.Exit(1)
		}
		folder, err = migrationFolder(strings.TrimSpace(string(tag)))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	// Ant's Main reads commands after argv[0].
	os.Args = os.Args[1:]
	store.MigrationCLI(engine, folder)
}

func migrationFolder(tag string) (string, error) {
	// A release may have migrations for only one dialect.
	paths, err := filepath.Glob("internal/server/store/migrations/*/versions/*-since-*")
	if err != nil {
		return "", err
	}
	last := 0
	for _, path := range paths {
		name := filepath.Base(path)
		prefix, release, _ := strings.Cut(name, "-since-")
		number, err := strconv.Atoi(prefix)
		if err != nil {
			return "", fmt.Errorf("invalid migration folder %q: %w", name, err)
		}
		if release == tag {
			return name, nil
		}
		last = max(last, number)
	}
	return fmt.Sprintf("%03d-since-%s", last+1, tag), nil
}
