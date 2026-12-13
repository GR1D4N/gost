package main

import "testing"

func TestTask(t *testing.T) {
	c := MakeCounter()
	for i := 1; i <= 3; i++ {
		if got := c(); got != i {
			t.Fatalf("вызов счётчика #%d вернул %d, ожидалось %d", i, got, i)
		}
	}
	c2 := MakeCounter()
	if got := c2(); got != 1 {
		t.Fatalf("новый счётчик вернул %d, ожидалось 1", got)
	}
}
