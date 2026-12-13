package main

import "testing"

func TestTask(t *testing.T) {
	c := &Counter{}
	if got := c.Add(3); got != 3 {
		t.Fatalf("Add(3) = %d", got)
	}
	if got := c.Add(2); got != 5 {
		t.Fatalf("Add(2) = %d", got)
	}
	var nilCounter *Counter
	if got := nilCounter.Add(10); got != 0 {
		t.Fatalf("nil-получатель вернул %d, ожидалось 0", got)
	}
}
