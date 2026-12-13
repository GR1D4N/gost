package main

import (
	"sort"
	"testing"
)

func TestTask(t *testing.T) {
	m := map[string]int{"b": 2, "a": 1, "c": 3}
	got := Keys(m)
	sort.Strings(got)
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("Keys(%v) = %v, ожидалось %v", m, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Keys(%v) = %v, ожидалось %v", m, got, want)
		}
	}
	if len(Keys(nil)) != 0 {
		t.Fatal("Keys(nil) должен вернуть пустой срез")
	}
}
