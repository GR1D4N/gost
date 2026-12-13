package main

import "testing"

func TestTask(t *testing.T) {
	if !IsPositiveRatio(4, 2) {
		t.Fatal("4/2 положительно")
	}
	if IsPositiveRatio(-4, 2) {
		t.Fatal("-4/2 отрицательно")
	}
	if IsPositiveRatio(1, 0) {
		t.Fatal("деление на ноль должно давать false")
	}
}
