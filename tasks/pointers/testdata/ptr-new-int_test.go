package main

import "testing"

func TestTask(t *testing.T) {
	p := NewInt(42)
	if p == nil {
		t.Fatal("NewInt вернул nil")
	}
	if *p != 42 {
		t.Fatalf("*NewInt(42) = %d, ожидалось 42", *p)
	}
}
