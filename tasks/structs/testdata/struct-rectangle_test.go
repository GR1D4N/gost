package main

import "testing"

func TestTask(t *testing.T) {
	r := Rectangle{Width: 5, Height: 3}
	if got := r.Area(); got != 15 {
		t.Fatalf("Rectangle{5, 3}.Area() = %v, ожидалось 15", got)
	}
}
