package utils

import "testing"

func TestAtoi(t *testing.T) {
	if got := Atoi(" 42 "); got != 42 {
		t.Fatalf("got %d", got)
	}
	if got := Atoi64("-7"); got != -7 {
		t.Fatalf("got %d", got)
	}
}
