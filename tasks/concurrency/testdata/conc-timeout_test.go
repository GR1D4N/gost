package main

import (
	"testing"
	"time"
)

func TestTask(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 7
	v, ok := ReceiveWithTimeout(ch, time.Second)
	if !ok || v != 7 {
		t.Fatalf("ReceiveWithTimeout с готовым каналом = (%d, %v), ожидалось (7, true)", v, ok)
	}

	empty := make(chan int)
	v, ok = ReceiveWithTimeout(empty, 10*time.Millisecond)
	if ok {
		t.Fatalf("ReceiveWithTimeout с пустым каналом = (%d, true), ожидалось (0, false)", v)
	}
}
