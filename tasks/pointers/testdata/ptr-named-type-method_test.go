package main

import "testing"

func TestTask(t *testing.T) {
	var temp Temperature = 20
	temp.Raise(2.5)
	if temp != 22.5 {
		t.Fatalf("temp = %v, ожидалось 22.5", temp)
	}
}
