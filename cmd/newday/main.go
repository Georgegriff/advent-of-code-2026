package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	root, err := moduleRoot()
	if err != nil {
		fatal(err)
	}

	day, err := dayToCreate(root, os.Args[1:])
	if err != nil {
		fatal(err)
	}

	dest := filepath.Join(root, dayName(day))
	if _, err := os.Stat(dest); err == nil {
		fatal(fmt.Errorf("%s already exists", dest))
	} else if !os.IsNotExist(err) {
		fatal(err)
	}

	if err := copyTree(filepath.Join(root, "template"), dest); err != nil {
		fatal(err)
	}

	fmt.Printf("created %s\n", dayName(day))
	fmt.Printf("  cd %s/part1 && go test\n", dayName(day))
	fmt.Printf("  cd %s/part1 && go run .\n", dayName(day))
	fmt.Printf("  cd %s/part1 && go run . ../inputs/input.txt\n", dayName(day))
}

func dayToCreate(root string, args []string) (int, error) {
	if len(args) == 0 {
		return nextDay(root)
	}
	if len(args) != 1 {
		return 0, fmt.Errorf("usage: newday [day]")
	}
	day, err := strconv.Atoi(args[0])
	if err != nil || day < 1 {
		return 0, fmt.Errorf("day must be a positive integer, got %q", args[0])
	}
	return day, nil
}

func nextDay(root string) (int, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0, err
	}

	maxDay := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		day, ok := parseDayName(entry.Name())
		if ok && day > maxDay {
			maxDay = day
		}
	}
	return maxDay + 1, nil
}

func parseDayName(name string) (int, bool) {
	rest, ok := strings.CutPrefix(name, "day-")
	if !ok || len(rest) != 2 {
		return 0, false
	}
	day, err := strconv.Atoi(rest)
	if err != nil || day < 1 {
		return 0, false
	}
	return day, true
}

func dayName(day int) string {
	return fmt.Sprintf("day-%02d", day)
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found from %s", dir)
		}
		dir = parent
	}
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Name() == ".DS_Store" {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		return copyFile(path, target, info.Mode())
	})
}

func copyFile(src, dst string, mode fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
