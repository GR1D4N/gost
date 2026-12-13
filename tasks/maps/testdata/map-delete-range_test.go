package main

import "testing"

func TestTask(t *testing.T) {
	m := map[int]int{1: 10, 2: 21, 3: 4, 4: 7, 5: 8}
	RemoveEven(m)
	if len(m) != 2 || m[2] != 21 || m[4] != 7 {
		t.Fatalf("после RemoveEven осталось %v", m)
	}
}
