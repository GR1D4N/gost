package main

import "testing"

func TestTask(t *testing.T) {
	if got := IntToString({{n}}); got != "{{n}}" {
		t.Fatalf("IntToString(%d) = %q, ожидалось %q", {{n}}, got, "{{n}}")
	}
}
