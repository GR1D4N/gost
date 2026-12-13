package main

import (
	"sync"
	"testing"
)

func TestTask(t *testing.T) {
	var c SafeCounter
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc()
		}()
	}
	wg.Wait()
	if got := c.Value(); got != 200 {
		t.Fatalf("после 200 конкурентных Inc() Value() = %d, ожидалось 200", got)
	}
}
