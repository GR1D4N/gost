package main

import "testing"

func TestTask(t *testing.T) {
	p := Point{X: 1, Y: 2}
	p.Move(3, 4)
	if p.X != 4 || p.Y != 6 {
		t.Fatalf("после Move(3, 4) точка = (%d, %d), ожидалось (4, 6)", p.X, p.Y)
	}
}
