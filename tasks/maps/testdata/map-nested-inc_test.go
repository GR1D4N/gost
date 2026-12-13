package main

import "testing"

func TestTask(t *testing.T) {
	m := map[string]map[string]int{}
	IncNested(m, "a", "x")
	IncNested(m, "a", "x")
	IncNested(m, "b", "y")
	if m["a"]["x"] != 2 || m["b"]["y"] != 1 {
		t.Fatalf("неверные счётчики: %v", m)
	}
}
