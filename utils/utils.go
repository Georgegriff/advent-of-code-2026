package utils

import (
	"fmt"
	"strconv"
	"strings"
)

func Atoi(s string) int {
	// BAD HELPER SHOULD RETURN ERROR NOT PANIC
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(fmt.Sprintf("atoi %q: %v", s, err))
	}
	return n
}

func Atoi64(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		panic(fmt.Sprintf("atoi64 %q: %v", s, err))
	}
	return n
}
