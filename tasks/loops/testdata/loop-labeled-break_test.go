package main

import "testing"

func TestTask(t *testing.T) {
	m := [][]int{{1, 2}, {3, 4, 5}}
	i, j := FindPair(m, 7)
	if i != 1 || j != 0 {
		t.Fatalf("FindPair(..., 7) = %d, %d", i, j)
	}
	i, j = FindPair(m, 100)
	if i != -1 || j != -1 {
		t.Fatalf("FindPair(..., 100) = %d, %d", i, j)
	}
}
