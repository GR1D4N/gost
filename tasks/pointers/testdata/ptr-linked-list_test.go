package main

import "testing"

func TestTask(t *testing.T) {
	head := &Node{Value: 1, Next: &Node{Value: 2, Next: &Node{Value: 3}}}
	if got := ListLen(head); got != 3 {
		t.Fatalf("ListLen = %d, ожидалось 3", got)
	}
	if got := ListLen(nil); got != 0 {
		t.Fatalf("ListLen(nil) = %d", got)
	}
}
