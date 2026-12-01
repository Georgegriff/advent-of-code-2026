package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNextDay(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"day-01", "day-03", "template", "day-notes"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	day, err := nextDay(root)
	if err != nil {
		t.Fatal(err)
	}
	if day != 4 {
		t.Fatalf("got day %d", day)
	}
}

func TestNextDayEmptyRepo(t *testing.T) {
	day, err := nextDay(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if day != 1 {
		t.Fatalf("got day %d", day)
	}
}

func TestDayToCreate(t *testing.T) {
	root := t.TempDir()
	day, err := dayToCreate(root, []string{"12"})
	if err != nil {
		t.Fatal(err)
	}
	if day != 12 {
		t.Fatalf("got %d", day)
	}

	if _, err := dayToCreate(root, []string{"0"}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := dayToCreate(root, []string{"a", "b"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestCopyTree(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "template")
	if err := os.MkdirAll(filepath.Join(src, "part1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "part1", "main.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, ".DS_Store"), []byte("junk"), 0o644); err != nil {
		t.Fatal(err)
	}

	dst := filepath.Join(root, "day-01")
	if err := copyTree(src, dst); err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(filepath.Join(dst, "part1", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "package main\n" {
		t.Fatalf("content = %q", content)
	}
	if _, err := os.Stat(filepath.Join(dst, ".DS_Store")); !os.IsNotExist(err) {
		t.Fatal("copied .DS_Store")
	}

	if err := copyTree(src, dst); err == nil {
		t.Fatal("expected error when destination files already exist")
	}
}
