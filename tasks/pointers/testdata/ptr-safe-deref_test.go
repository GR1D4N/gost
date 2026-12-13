package main

import "testing"

func TestTask(t *testing.T) {
	if got := SafeDeref(nil); got != 0 {
		t.Fatalf("SafeDeref(nil) = %d, ожидалось 0", got)
	}
	v := 41
	if got := SafeDeref(&v); got != 41 {
		t.Fatalf("SafeDeref(&41) = %d, ожидалось 41", got)
	}
}
