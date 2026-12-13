package main

import "testing"

func TestTask(t *testing.T) {
	a, b := 1, 2
	Swap(&a, &b)
	if a != 2 || b != 1 {
		t.Fatalf("после Swap a = %d, b = %d, ожидалось a = 2, b = 1", a, b)
	}
}
