package main

import (
	"errors"
	"testing"
)

func TestTask(t *testing.T) {
	e1 := errors.New("one")
	e2 := errors.New("two")
	joined := Collect([]error{e1, nil, e2})
	if joined == nil {
		t.Fatal("ожидалась объединённая ошибка")
	}
	if !errors.Is(joined, e1) || !errors.Is(joined, e2) {
		t.Fatalf("errors.Is не находит исходные ошибки в %v", joined)
	}
	if got := Collect([]error{nil, nil}); got != nil {
		t.Fatalf("Collect(nil...) = %v, ожидался nil", got)
	}
}
