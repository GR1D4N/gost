package main

import "testing"

func TestTask(t *testing.T) {
	m := [][]int{{1, 2}, {3, 0, 5}, {4}}
	if got := SumRowsWithoutZeros(m); got != 7 {
		t.Fatalf("SumRowsWithoutZeros = %d, ожидалось 7", got)
	}
}
