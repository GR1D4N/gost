package main

import "testing"

func TestTask(t *testing.T) {
	if zeroInt != 0 || zeroString != "" || zeroBool {
		t.Fatal("неверные нулевые значения примитивов")
	}
	if zeroSlice != nil || zeroMap != nil || zeroPtr != nil {
		t.Fatal("срезы, мапы и указатели должны быть nil")
	}
}
