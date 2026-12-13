package main

import "testing"

func TestTask(t *testing.T) {
	l := &Lazy{}
	if got := l.Get(); got != 42 {
		t.Fatalf("Get() = %d", got)
	}
	l.value = 7
	if got := l.Get(); got != 7 {
		t.Fatalf("Once не должен выполняться повторно, Get() = %d", got)
	}
}
