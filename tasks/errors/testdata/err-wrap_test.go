package main

import (
	"errors"
	"testing"
)

func TestTask(t *testing.T) {
	wrapped := WrapError(ErrInvalid)
	if wrapped == nil {
		t.Fatal("WrapError вернула nil")
	}
	if !errors.Is(wrapped, ErrInvalid) {
		t.Fatalf("errors.Is(WrapError(ErrInvalid), ErrInvalid) = false; ошибка не обёрнута через %%w")
	}
	if wrapped.Error() == ErrInvalid.Error() {
		t.Fatal("обёрнутая ошибка должна содержать дополнительный контекст")
	}
}
