package main

import "testing"

func TestTask(t *testing.T) {
	if got, ok := ToString("go"); !ok || got != "go" {
		t.Fatalf("ToString(\"go\") = %q, %v", got, ok)
	}
	if got, ok := ToString(42); ok || got != "" {
		t.Fatalf("ToString(42) = %q, %v", got, ok)
	}
}
