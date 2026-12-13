package main

import "testing"

func TestTask(t *testing.T) {
	h := Handler{Fn: func(x int) int { return x * 2 }}
	if got := h.Call(3); got != 6 {
		t.Fatalf("Call(3) = %d", got)
	}
}
