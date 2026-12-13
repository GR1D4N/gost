package main

import "testing"

func TestTask(t *testing.T) {
	p := MakePoint(3, 4)
	if p.X != 3 || p.Y != 4 {
		t.Fatalf("MakePoint(3, 4) = %+v", p)
	}
}
