package main

import "testing"

func TestTask(t *testing.T) {
	var s Stack
	s.Push(1)
	s.Push(2)
	if s.Len() != 2 {
		t.Fatalf("Len = %d", s.Len())
	}
	if v, ok := s.Pop(); !ok || v != 2 {
		t.Fatalf("Pop = %d, %v", v, ok)
	}
	if v, ok := s.Pop(); !ok || v != 1 {
		t.Fatalf("Pop = %d, %v", v, ok)
	}
	if _, ok := s.Pop(); ok {
		t.Fatal("Pop на пустом стеке должен вернуть false")
	}
}
