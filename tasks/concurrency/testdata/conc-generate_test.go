package main

import "testing"

func TestTask(t *testing.T) {
	ch := Generate(5)
	got := []int{}
	for v := range ch {
		got = append(got, v)
	}
	want := []int{0, 1, 2, 3, 4}
	if len(got) != len(want) {
		t.Fatalf("Generate(5) выдал %v, ожидалось %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Generate(5) выдал %v, ожидалось %v", got, want)
		}
	}
	if len(Generate(0)) != 0 {
		// Проверяем именно закрытый канал, а не длину буфера.
		for range Generate(0) {
			t.Fatal("Generate(0) не должен присылать значения")
		}
	}
}
