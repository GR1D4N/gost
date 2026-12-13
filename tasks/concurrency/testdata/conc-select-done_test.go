package main

import "testing"

func TestTask(t *testing.T) {
	nums := make(chan int, 3)
	nums <- 1
	nums <- 2
	close(nums)
	if got := SumUntilDone(nums, make(chan struct{})); got != 3 {
		t.Fatalf("SumUntilDone = %d, ожидалось 3", got)
	}

	done := make(chan struct{})
	close(done)
	if got := SumUntilDone(make(chan int), done); got != 0 {
		t.Fatalf("при закрытом done получили %d", got)
	}
}
