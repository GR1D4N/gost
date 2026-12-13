package main

import "testing"

func TestTask(t *testing.T) {
	x := 42
	SetToZero(&x)
	if x != 0 {
		t.Fatalf("после SetToZero x = %d, ожидалось 0", x)
	}
}
