package main

import "testing"

func TestTask(t *testing.T) {
	vowels := []rune{'a', 'e', 'i', 'o', 'u'}
	for _, ch := range vowels {
		if !IsVowel(ch) {
			t.Fatalf("IsVowel(%q) = false, ожидалось true", ch)
		}
	}
	others := []rune{'b', 'z', 'A', ' '}
	for _, ch := range others {
		if IsVowel(ch) {
			t.Fatalf("IsVowel(%q) = true, ожидалось false", ch)
		}
	}
}
