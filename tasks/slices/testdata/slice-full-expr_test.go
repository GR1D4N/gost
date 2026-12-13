package main

import "testing"

func TestTask(t *testing.T) {
	s := []int{1, 2, 3, 4}
	got := FirstTwo(s)
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("FirstTwo = %v", got)
	}
	got = append(got, 9)
	if s[2] != 3 {
		t.Fatalf("append изменил исходный срез: %v", s)
	}
}
