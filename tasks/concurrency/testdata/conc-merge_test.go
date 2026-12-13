package main

import "testing"

func TestTask(t *testing.T) {
	a := make(chan int, 3)
	a <- 1
	a <- 2
	close(a)
	b := make(chan int, 3)
	b <- 3
	b <- 4
	close(b)

	seen := map[int]bool{}
	for v := range Merge(a, b) {
		seen[v] = true
	}
	for _, v := range []int{1, 2, 3, 4} {
		if !seen[v] {
			t.Fatalf("в результате Merge нет значения %d", v)
		}
	}
	if len(seen) != 4 {
		t.Fatalf("Merge вернул лишние значения: %v", seen)
	}
}
