package main

import (
	"errors"
	"fmt"
	"testing"
)

func TestTask(t *testing.T) {
	wrapped := fmt.Errorf("request failed: %w", &CodeError{Code: 404})
	code, ok := CodeOf(wrapped)
	if !ok || code != 404 {
		t.Fatalf("CodeOf(wrapped) = %d, %v", code, ok)
	}
	if _, ok := CodeOf(errors.New("plain")); ok {
		t.Fatal("для обычной ошибки CodeOf должен вернуть false")
	}
}
