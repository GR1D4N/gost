package main

import "testing"

func TestTask(t *testing.T) {
	a, b, c := Rotate(1, 2, 3)
	if a != 2 || b != 3 || c != 1 {
		t.Fatalf("Rotate(1, 2, 3) = %d, %d, %d", a, b, c)
	}
}
