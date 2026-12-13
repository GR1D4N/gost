package main

import "testing"

func TestTask(t *testing.T) {
	q, r := DivMod(17, 5)
	if q != 3 || r != 2 {
		t.Fatalf("DivMod(17, 5) = %d, %d", q, r)
	}
}
