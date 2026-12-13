package main

import "testing"

func TestTask(t *testing.T) {
	got := DeferOrder()
	want := []string{"third", "second", "first"}
	if len(got) != len(want) {
		t.Fatalf("DeferOrder() = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("DeferOrder() = %v, ожидалось %v", got, want)
		}
	}
}
