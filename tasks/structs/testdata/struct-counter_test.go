package main

import "testing"

func TestTask(t *testing.T) {
	var c Counter
	c.Increment()
	c.Increment()
	if got := c.Value(); got != 2 {
		t.Fatalf("после двух Increment() Value() = %d, ожидалось 2", got)
	}
}
