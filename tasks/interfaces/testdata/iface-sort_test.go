package main

import "testing"

func TestTask(t *testing.T) {
	in := []string{"ccc", "a", "bb"}
	got := SortWords(in)
	want := []string{"a", "bb", "ccc"}
	if len(got) != len(want) {
		t.Fatalf("SortWords = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SortWords = %v, ожидалось %v", got, want)
		}
	}
	if in[0] != "ccc" {
		t.Fatalf("исходный срез изменился: %v", in)
	}
}
