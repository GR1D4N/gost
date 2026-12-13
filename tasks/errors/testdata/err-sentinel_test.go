package main

import (
	"errors"
	"testing"
)

func TestTask(t *testing.T) {
	idx, err := Find([]int{4, 8, 15}, 8)
	if err != nil || idx != 1 {
		t.Fatalf("Find(...8) = (%d, %v), ожидалось (1, nil)", idx, err)
	}
	idx, err = Find([]int{4, 8, 15}, 99)
	if idx != -1 {
		t.Fatalf("Find(...99) вернула индекс %d, ожидалось -1", idx)
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Find(...99) вернула %v, ожидалось ErrNotFound", err)
	}
}
