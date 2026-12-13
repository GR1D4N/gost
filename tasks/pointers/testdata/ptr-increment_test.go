package main

import "testing"

func TestTask(t *testing.T) {
	x := 5
	Increment(&x)
	if x != 6 {
		t.Fatalf("после Increment(&x) x = %d, ожидалось 6", x)
	}
	y := -2
	Increment(&y)
	if y != -1 {
		t.Fatalf("после Increment(&y) y = %d, ожидалось -1", y)
	}
}
