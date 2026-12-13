package main

import (
	"errors"
	"testing"
)

func TestTask(t *testing.T) {
	m := MultiError{errors.New("first"), errors.New("second")}
	if got := m.Error(); got != "first; second" {
		t.Fatalf("Error() = %q", got)
	}
	var err error = m
	if err.Error() != "first; second" {
		t.Fatalf("MultiError должен реализовывать error")
	}
}
