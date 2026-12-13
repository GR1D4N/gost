package main

import "testing"

func TestTask(t *testing.T) {
	if got := CollatzSteps(1); got != 0 {
		t.Fatalf("CollatzSteps(1) = %d", got)
	}
	if got := CollatzSteps(6); got != 8 {
		t.Fatalf("CollatzSteps(6) = %d", got)
	}
}
