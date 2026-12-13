package main

import (
	"fmt"
	"testing"
)

func TestTask(t *testing.T) {
	if got := fmt.Sprint(Color(1)); got != "green" {
		t.Fatalf("fmt.Sprint(Color(1)) = %q", got)
	}
	if got := fmt.Sprint(Color(9)); got != "unknown" {
		t.Fatalf("fmt.Sprint(Color(9)) = %q", got)
	}
}
