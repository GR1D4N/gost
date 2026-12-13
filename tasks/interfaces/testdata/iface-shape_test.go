package main

import "testing"

type gostTestShape struct{}

func (gostTestShape) Area() float64 { return 3 }

var _ Shape = gostTestShape{}

func TestTask(t *testing.T) {
	var s Shape = gostTestShape{}
	if got := s.Area(); got != 3 {
		t.Fatalf("Area() = %v, ожидалось 3", got)
	}
}
