package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestTask(t *testing.T) {
	base := errors.New("base")
	wrapped := fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", base))
	if got := RootCause(wrapped); got != base {
		t.Fatalf("RootCause = %v, ожидалось %v", got, base)
	}
	if got := RootCause(base); got != base {
		t.Fatalf("RootCause(base) = %v", got)
	}
}
