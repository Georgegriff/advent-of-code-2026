package readfile

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

type OnReadLine func(line string) error

const maxLineSize = 32 << 20

func Lines(path string) ([]string, error) {
	var lines []string
	err := Scan(path, func(line string) error {
		lines = append(lines, line)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return lines, nil
}

func Text(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	return string(content), nil
}

func Scan(path string, fn func(line string) error) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), maxLineSize)
	for scanner.Scan() {
		if err := fn(scanner.Text()); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan %s: %w", path, err)
	}
	return nil
}

func ReadFileToString(path string) string {
	file := Open(path)
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("error reading file: %v", err)
	}
	return string(content)
}

func WriteFileFromString(path string, content string) {
	file, err := os.Create(path)
	if err != nil {
		log.Fatalf("error creating file: %v", err)
	}
	defer file.Close()

	_, err = file.WriteString(content)
	if err != nil {
		log.Fatalf("error writing to file: %v", err)
	}
}

func Open(path string) *os.File {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}

	return file
}

func ReadLine(f *os.File, callback OnReadLine) error {

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()

		if err := callback(line); err != nil {
			return fmt.Errorf("callback error: %w", err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	return nil

}

func ToInt(num string) int {
	i, err := strconv.Atoi(num)
	if err != nil {
		log.Fatal(err)
	}
	return i
}
