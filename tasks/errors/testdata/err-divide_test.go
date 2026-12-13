package main

import (
	"math"
	"testing"
)

func TestTask(t *testing.T) {
	got, err := Divide(10, 4)
	if err != nil {
		t.Fatalf("Divide(10, 4) вернула ошибку: %v", err)
	}
	if math.Abs(got-2.5) > 1e-9 {
		t.Fatalf("Divide(10, 4) = %v, ожидалось 2.5", got)
	}
	if _, err := Divide(1, 0); err == nil {
		t.Fatal("Divide(1, 0) должна вернуть ошибку")
	}
}
