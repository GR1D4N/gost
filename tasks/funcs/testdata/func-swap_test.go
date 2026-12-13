package main

import "testing"

func TestTask(t *testing.T) {
	a, b := Swap("alpha", "beta")
	if a != "beta" || b != "alpha" {
		t.Fatalf("Swap(%q, %q) = (%q, %q), ожидалось (%q, %q)", "alpha", "beta", a, b, "beta", "alpha")
	}
	x, y := Swap("", "go")
	if x != "go" || y != "" {
		t.Fatalf("Swap(%q, %q) = (%q, %q), ожидалось (%q, %q)", "", "go", x, y, "go", "")
	}
}
