package main

import "testing"

func TestTask(t *testing.T) {
	got := RemoveFirst([]int{1, 2, 3})
	if len(got) != 2 || got[0] != 2 || got[1] != 3 {
		t.Fatalf("RemoveFirst = %v", got)
	}
	if got := RemoveFirst(nil); len(got) != 0 {
		t.Fatalf("RemoveFirst(nil) = %v", got)
	}
}
