package main

import "testing"

func TestTask(t *testing.T) {
	if got := AsFloat(); got != float64({{n}}) {
		t.Fatalf("AsFloat() = %v", got)
	}
	if got := AsInt(); got != {{n}} {
		t.Fatalf("AsInt() = %d", got)
	}
}
