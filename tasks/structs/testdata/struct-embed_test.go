package main

import "testing"

func TestTask(t *testing.T) {
	e := Employee{
		User:   User{Name: "Ada", Age: 36},
		Salary: 100,
	}
	if e.Name != "Ada" || e.Age != 36 || e.Salary != 100 {
		t.Fatalf("Employee = %+v, поля встроенной структуры или Salary неверны", e)
	}
}
