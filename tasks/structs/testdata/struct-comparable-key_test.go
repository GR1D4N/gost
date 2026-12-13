package main

import "testing"

func TestTask(t *testing.T) {
	cells := []Cell{{1, 2}, {1, 2}, {3, 4}}
	if got := CountUnique(cells); got != 2 {
		t.Fatalf("CountUnique = %d, ожидалось 2", got)
	}
}
