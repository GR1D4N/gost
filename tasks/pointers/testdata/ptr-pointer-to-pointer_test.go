package main

import "testing"

func TestTask(t *testing.T) {
	var p *int
	SetPtr(&p, 42)
	if p == nil || *p != 42 {
		t.Fatalf("после SetPtr p = %v", p)
	}
}
