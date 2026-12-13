package main

import "testing"

func TestTask(t *testing.T) {
	if got := SumArray([5]int{1, 2, 3, 4, 5}); got != 15 {
		t.Fatalf("SumArray([1 2 3 4 5]) = %d, ожидалось 15", got)
	}
	if got := SumArray([5]int{}); got != 0 {
		t.Fatalf("SumArray([0 0 0 0 0]) = %d, ожидалось 0", got)
	}
}
