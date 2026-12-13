package main

import (
	"errors"
	"testing"
)

func TestTask(t *testing.T) {
	if err := Validate(20); err != nil {
		t.Fatalf("Validate(20) = %v, ожидалось nil", err)
	}
	err := Validate(-1)
	if err == nil {
		t.Fatal("Validate(-1) должна вернуть ошибку")
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("Validate(-1) вернула %T, ожидался *ValidationError", err)
	}
	if ve.Field != "age" {
		t.Fatalf("ValidationError.Field = %q, ожидалось %q", ve.Field, "age")
	}
}
