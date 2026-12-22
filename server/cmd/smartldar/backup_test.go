package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Every table created by a migration is in the backup, unless it is left out on purpose.
func TestBackupCoversAllTables(t *testing.T) {
	files, err := filepath.Glob("../../internal/db/migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatal("migrations not found", err)
	}
	in := map[string]bool{}
	for _, tb := range allBackupTables() {
		if in[tb] {
			t.Errorf("%s listed twice", tb)
		}
		in[tb] = true
	}
	re := regexp.MustCompile(`(?m)^CREATE TABLE (\w+)`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			if !in[m[1]] && notBackedUp[m[1]] == "" {
				t.Errorf("%s (%s) is not in the backup", m[1], filepath.Base(f))
			}
		}
	}
}
