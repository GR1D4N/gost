package main

import "testing"

func TestTask(t *testing.T) {
	got, err := SafeDiv(6, 3)
	if err != nil || got != 2 {
		t.Fatalf("SafeDiv(6, 3) = %d, %v", got, err)
	}
	_, err = SafeDiv(1, 0)
	if err == nil || err.Error() != "division by zero" {
		t.Fatalf("SafeDiv(1, 0) error = %v", err)
	}
}
