package main

import "testing"

func TestTask(t *testing.T) {
	q := NewQueue(2)
	q.Push(1)
	q.Push(2)
	if v, ok := q.Pop(); !ok || v != 1 {
		t.Fatalf("Pop = %d, %v", v, ok)
	}
	if v, ok := q.Pop(); !ok || v != 2 {
		t.Fatalf("Pop = %d, %v", v, ok)
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("Pop на пустой очереди должен вернуть false")
	}
}
