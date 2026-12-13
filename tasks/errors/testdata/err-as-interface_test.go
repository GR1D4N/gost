package main

import (
	"errors"
	"fmt"
	"testing"
)

type tempErr struct{}

func (tempErr) Error() string    { return "temporary" }
func (tempErr) Temporary() bool  { return true }

type permErr struct{}

func (permErr) Error() string    { return "permanent" }
func (permErr) Temporary() bool  { return false }

func TestTask(t *testing.T) {
	if !IsTemporary(fmt.Errorf("wrapped: %w", tempErr{})) {
		t.Fatal("tempErr должен считаться временным")
	}
	if IsTemporary(fmt.Errorf("wrapped: %w", permErr{})) {
		t.Fatal("permErr не должен считаться временным")
	}
	if IsTemporary(errors.New("plain")) {
		t.Fatal("обычная ошибка не должна считаться временной")
	}
}
