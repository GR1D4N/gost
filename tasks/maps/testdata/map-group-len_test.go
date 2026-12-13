package main

import "testing"

func TestTask(t *testing.T) {
	got := GroupByLen([]string{"go", "rust", "c", "java"})
	if len(got[2]) != 1 || got[2][0] != "go" {
		t.Fatalf("группа длины 2: %v", got[2])
	}
	if len(got[1]) != 1 || got[1][0] != "c" {
		t.Fatalf("группа длины 1: %v", got[1])
	}
	if len(got[4]) != 2 || got[4][0] != "rust" || got[4][1] != "java" {
		t.Fatalf("группа длины 4: %v", got[4])
	}
}
