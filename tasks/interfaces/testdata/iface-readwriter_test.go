package main

import "testing"

type buffer struct{ s string }

func (b *buffer) Read() string   { return b.s }
func (b *buffer) Write(s string) { b.s = s }

func TestTask(t *testing.T) {
	var rw ReadWriter = &buffer{}
	rw.Write("go")
	if got := rw.Read(); got != "go" {
		t.Fatalf("Read = %q", got)
	}
}
