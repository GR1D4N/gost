package main

import "testing"

func TestTask(t *testing.T) {
	x := 7
	Double(&x)
	if x != 14 {
		t.Fatalf("после Double(&x) x = %d, ожидалось 14", x)
	}
}
