package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	want := []string{
		"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz",
		"11", "Fizz", "13", "14", "FizzBuzz",
	}
	got := FizzBuzz(15)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FizzBuzz(15) = %v, ожидалось %v", got, want)
	}
}
