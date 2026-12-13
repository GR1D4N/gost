package main

import "testing"

func TestTask(t *testing.T) {
	if got := DoubleIfSmall(3); got != 6 {
		t.Fatalf("DoubleIfSmall(3) = %d", got)
	}
	if got := DoubleIfSmall(7); got != 7 {
		t.Fatalf("DoubleIfSmall(7) = %d", got)
	}
}
