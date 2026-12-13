package main

import "testing"

func TestTask(t *testing.T) {
	if got := SumNumbers(1, 2.5, "x", true, 3); got != 6.5 {
		t.Fatalf("SumNumbers = %v, ожидалось 6.5", got)
	}
}
