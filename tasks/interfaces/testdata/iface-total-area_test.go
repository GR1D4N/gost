package main

import "testing"

func TestTask(t *testing.T) {
	shapes := []Shape{
		Rectangle{Width: 2, Height: 3},
		Rectangle{Width: 4, Height: 5},
	}
	if got := TotalArea(shapes); got != 26 {
		t.Fatalf("TotalArea(...) = %v, ожидалось 26", got)
	}
	if got := TotalArea(nil); got != 0 {
		t.Fatalf("TotalArea(nil) = %v, ожидалось 0", got)
	}
}
