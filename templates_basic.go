package main

import (
	"fmt"
	"math/rand"
	"strconv"
)

// ============================== ПЕРЕМЕННЫЕ ==============================

func varTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		varDeclTask,
		varPairTask,
		varShortTask,
		varConstTask,
		varBoolTask,
		varToFloatTask,
		varItoaTask,
	}
}

func varDeclTask(r *rand.Rand) *Task {
	name := pick(r, taskNames())
	typ := pick(r, []string{"int", "string", "float64"})
	var val string
	switch typ {
	case "int":
		val = strconv.Itoa(between(r, 1, 99))
	case "string":
		val = quote(pick(r, taskStrings()))
	case "float64":
		val = fmt.Sprintf("%.2f", 1+float64(r.Intn(900))/100)
	}
	t := baseTask(
		fmt.Sprintf("На уровне пакета объяви переменную `%s` типа `%s` со значением `%s`.", name, typ, val),
		fmt.Sprintf("Переменная называется `%s`.", name),
		fmt.Sprintf("Тип переменной — `%s`.", typ),
		fmt.Sprintf("Значение — `%s`.", val),
	)
	t.checks = []checkFn{checkVar(name, typ, val)}
	t.skipBuild = true
	t.Difficulty = 1
	return t
}

func varPairTask(r *rand.Rand) *Task {
	name := pick(r, taskStrings())
	age := between(r, 18, 70)
	t := baseTask(
		fmt.Sprintf("На уровне пакета объяви две переменные: `personName` типа `string` со значением `%s` и `personAge` типа `int` со значением `%d`.", quote(name), age),
		"`personName` — строка с указанным значением.",
		"`personAge` — целое число с указанным значением.",
	)
	t.checks = []checkFn{
		checkVar("personName", "string", quote(name)),
		checkVar("personAge", "int", strconv.Itoa(age)),
	}
	t.skipBuild = true
	t.Difficulty = 1
	return t
}

func varShortTask(r *rand.Rand) *Task {
	name := pick(r, taskNames())
	val := between(r, 2, 500)
	t := baseTask(
		fmt.Sprintf("Внутри функции `main` создай переменную `%s` через короткое объявление `:=` со значением `%d`.", name, val),
		fmt.Sprintf("Используй именно `%s := ...`.", name),
		fmt.Sprintf("Значение — `%d`.", val),
		"Код должен находиться внутри функции `main`.",
	)
	t.checks = []checkFn{checkShortVar(name, val)}
	t.skipBuild = true
	t.Difficulty = 1
	return t
}

func varConstTask(r *rand.Rand) *Task {
	type c struct {
		name string
		val  string
		hint string
	}
	items := []c{
		{"MaxRetries", "3", "целое число"},
		{"AppName", quote("gost"), "строка"},
		{"Pi", "3.14", "число с плавающей точкой"},
		{"DefaultPort", "8080", "целое число"},
		{"DebugMode", "false", "логическое значение"},
	}
	it := pick(r, items)
	t := baseTask(
		fmt.Sprintf("На уровне пакета объяви константу `%s` со значением `%s`.", it.name, it.val),
		fmt.Sprintf("Используй ключевое слово `const`."),
		fmt.Sprintf("Значение константы — `%s` (%s).", it.val, it.hint),
	)
	t.checks = []checkFn{checkConst(it.name, it.val)}
	t.skipBuild = true
	t.Difficulty = 1
	return t
}

func varBoolTask(r *rand.Rand) *Task {
	name := pick(r, []string{"isReady", "enabled", "debug", "hasAccess"})
	val := pick(r, []string{"true", "false"})
	t := baseTask(
		fmt.Sprintf("На уровне пакета объяви переменную `%s` типа `bool` со значением `%s`.", name, val),
		fmt.Sprintf("Имя — `%s`, тип — `bool`.", name),
		fmt.Sprintf("Значение — `%s`.", val),
	)
	t.checks = []checkFn{checkVar(name, "bool", val)}
	t.skipBuild = true
	t.Difficulty = 1
	return t
}

func varToFloatTask(r *rand.Rand) *Task {
	n := between(r, 2, 50)
	test := fmt.Sprintf(`package main

import "testing"

func TestTask(t *testing.T) {
	got := ToFloat(%d)
	if got != float64(%d) {
		t.Fatalf("ToFloat(%%d) = %%v, ожидалось %%v", %d, got, float64(%d))
	}
}
`, n, n, n, n)
	t := baseTask(
		fmt.Sprintf("Напиши функцию `ToFloat(n int) float64`, которая возвращает число `n`, преобразованное в `float64`. Например, `ToFloat(%d)` должно вернуть `%d` как вещественное число.", n, n),
		"Сигнатура: `func ToFloat(n int) float64`.",
		"Используй явное преобразование типа `float64(n)`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkFunc("ToFloat", []string{"int"}, []string{"float64"}))
}

func varItoaTask(r *rand.Rand) *Task {
	n := between(r, 10, 999)
	test := fmt.Sprintf(`package main

import "testing"

func TestTask(t *testing.T) {
	if got := IntToString(%d); got != "%d" {
		t.Fatalf("IntToString(%%d) = %%q, ожидалось %%q", %d, got, "%d")
	}
}
`, n, n, n, n)
	t := baseTask(
		fmt.Sprintf("Напиши функцию `IntToString(n int) string`, которая превращает число в строку с помощью `strconv.Itoa`. Например, `IntToString(%d)` должно вернуть `%s`.", n, quote(strconv.Itoa(n))),
		"Сигнатура: `func IntToString(n int) string`.",
		"Используй вызов `strconv.Itoa`, а не `fmt.Sprintf`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("IntToString", []string{"int"}, []string{"string"}),
		checkCall("strconv", "Itoa", "Используй `strconv.Itoa` для преобразования числа в строку."),
	)
}

// ============================== УСЛОВИЯ ==============================

func conditionTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		condSignTask,
		condMaxTask,
		condGradeTask,
		condLeapTask,
		condSwitchDayTask,
		condVowelTask,
		condVoteTask,
	}
}

func condSignTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{-42, "negative"}, {-1, "negative"}, {0, "zero"}, {1, "positive"}, {42, "positive"},
	}
	for _, c := range cases {
		if got := Sign(c.n); got != c.want {
			t.Fatalf("Sign(%d) = %q, ожидалось %q", c.n, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `Sign(n int) string`, которая возвращает `\"positive\"`, `\"negative\"` или `\"zero\"` в зависимости от знака числа.",
		"Сигнатура: `func Sign(n int) string`.",
		"Используй конструкцию `if` / `else if` / `else` (или ранние `return`).",
		"Для нуля верни именно `\"zero\"`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("Sign", []string{"int"}, []string{"string"}),
		checkInFunc("Sign", func(n astNode) bool { return n.Kind == "if" }, "В функции `Sign` нужен `if`."),
	)
}

func condMaxTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{2, 3, 3}, {3, 2, 3}, {-1, -5, -1}, {0, 0, 0}, {100, 99, 100},
	}
	for _, c := range cases {
		if got := Max(c.a, c.b); got != c.want {
			t.Fatalf("Max(%d, %d) = %d, ожидалось %d", c.a, c.b, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `Max(a, b int) int`, которая возвращает большее из двух чисел, используя `if` / `else`.",
		"Сигнатура: `func Max(a, b int) int`.",
		"Не используй встроенную функцию `max` — нужна практика условий.",
	)
	t.Difficulty = 1
	return withTests(t, test,
		checkFunc("Max", []string{"int", "int"}, []string{"int"}),
		checkInFunc("Max", func(n astNode) bool { return n.Kind == "if" }, "В функции `Max` нужен `if`."),
	)
}

func condGradeTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		score int
		want  string
	}{
		{100, "A"}, {90, "A"}, {89, "B"}, {75, "B"}, {74, "C"}, {60, "C"}, {59, "F"}, {0, "F"},
	}
	for _, c := range cases {
		if got := Grade(c.score); got != c.want {
			t.Fatalf("Grade(%d) = %q, ожидалось %q", c.score, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `Grade(score int) string`, которая возвращает оценку: `\"A\"` при score ≥ 90, `\"B\"` при score ≥ 75, `\"C\"` при score ≥ 60, иначе `\"F\"`.",
		"Сигнатура: `func Grade(score int) string`.",
		"Используй цепочку `if` / `else if` / `else`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("Grade", []string{"int"}, []string{"string"}),
		checkInFunc("Grade", func(n astNode) bool { return n.Kind == "if" }, "В функции `Grade` нужен `if`."),
	)
}

func condLeapTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		year int
		want bool
	}{
		{2024, true}, {2023, false}, {1900, false}, {2000, true}, {1600, true}, {2100, false},
	}
	for _, c := range cases {
		if got := IsLeapYear(c.year); got != c.want {
			t.Fatalf("IsLeapYear(%d) = %v, ожидалось %v", c.year, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `IsLeapYear(year int) bool`, которая определяет, является ли год високосным. Год високосный, если делится на 4, но не на 100, либо делится на 400.",
		"Сигнатура: `func IsLeapYear(year int) bool`.",
		"Используй `if` и оператор остатка от деления `%`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("IsLeapYear", []string{"int"}, []string{"bool"}),
		checkInFunc("IsLeapYear", func(n astNode) bool { return n.Kind == "if" }, "В функции `IsLeapYear` нужен `if`."),
	)
}

func condSwitchDayTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ day, want string }{
		{"mon", "weekday"}, {"tue", "weekday"}, {"wed", "weekday"}, {"thu", "weekday"}, {"fri", "weekday"},
		{"sat", "weekend"}, {"sun", "weekend"}, {"xyz", "unknown"},
	}
	for _, c := range cases {
		if got := DayType(c.day); got != c.want {
			t.Fatalf("DayType(%q) = %q, ожидалось %q", c.day, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `DayType(day string) string`, которая по короткому названию дня возвращает `\"weekday\"`, `\"weekend\"` или `\"unknown\"`. Используй `switch`.",
		"Сигнатура: `func DayType(day string) string`.",
		"`sat` и `sun` — выходные, `mon`…`fri` — будни.",
		"Для остальных значений верни `\"unknown\"` (ветка `default`).",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("DayType", []string{"string"}, []string{"string"}),
		checkInFunc("DayType", func(n astNode) bool { return n.Kind == "switch" }, "В функции `DayType` нужен `switch`."),
	)
}

func condVowelTask(r *rand.Rand) *Task {
	test := `package main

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
`
	t := baseTask(
		"Напиши функцию `IsVowel(ch rune) bool`, которая проверяет, является ли символ строчной гласной (`a`, `e`, `i`, `o`, `u`). Используй `switch`.",
		"Сигнатура: `func IsVowel(ch rune) bool`.",
		"Заглавные гласные и согласные должны возвращать `false`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("IsVowel", []string{"rune"}, []string{"bool"}),
		checkInFunc("IsVowel", func(n astNode) bool { return n.Kind == "switch" }, "В функции `IsVowel` нужен `switch`."),
	)
}

func condVoteTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		age     int
		citizen bool
		want    bool
	}{
		{18, true, true}, {17, true, false}, {30, false, false}, {65, true, true},
	}
	for _, c := range cases {
		if got := CanVote(c.age, c.citizen); got != c.want {
			t.Fatalf("CanVote(%d, %v) = %v, ожидалось %v", c.age, c.citizen, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `CanVote(age int, citizen bool) bool`, которая возвращает `true`, только если человеку есть 18 лет и он является гражданином.",
		"Сигнатура: `func CanVote(age int, citizen bool) bool`.",
		"Используй логический оператор `&&`.",
	)
	t.Difficulty = 1
	return withTests(t, test,
		checkFunc("CanVote", []string{"int", "bool"}, []string{"bool"}),
		checkInFunc("CanVote", func(n astNode) bool { return n.Kind == "and" }, "В функции `CanVote` используй `&&`."),
	)
}

// ============================== ЦИКЛЫ ==============================

func loopTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		loopSumTask,
		loopFactorialTask,
		loopVowelsTask,
		loopReverseTask,
		loopSumDigitsTask,
		loopFizzBuzzTask,
		loopMaxTask,
	}
}

func loopSumTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0}, {1, 1}, {5, 15}, {10, 55}, {100, 5050},
	}
	for _, c := range cases {
		if got := SumTo(c.n); got != c.want {
			t.Fatalf("SumTo(%d) = %d, ожидалось %d", c.n, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `SumTo(n int) int`, которая возвращает сумму всех целых чисел от 1 до `n` включительно. Используй цикл `for`.",
		"Сигнатура: `func SumTo(n int) int`.",
		"Для `n ≤ 0` верни `0`.",
		"Не используй формулу суммы — нужен цикл.",
	)
	t.Difficulty = 1
	return withTests(t, test,
		checkFunc("SumTo", []string{"int"}, []string{"int"}),
		checkInFunc("SumTo", func(n astNode) bool { return n.Kind == "for" }, "В функции `SumTo` нужен цикл `for`."),
	)
}

func loopFactorialTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 1}, {1, 1}, {5, 120}, {6, 720}, {10, 3628800},
	}
	for _, c := range cases {
		if got := Factorial(c.n); got != c.want {
			t.Fatalf("Factorial(%d) = %d, ожидалось %d", c.n, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `Factorial(n int) int`, которая возвращает факториал числа `n`, используя цикл `for`.",
		"Сигнатура: `func Factorial(n int) int`.",
		"Помни, что `0! = 1`.",
		"Не используй рекурсию.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("Factorial", []string{"int"}, []string{"int"}),
		checkInFunc("Factorial", func(n astNode) bool { return n.Kind == "for" }, "В функции `Factorial` нужен цикл `for`."),
	)
}

func loopVowelsTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"", 0}, {"go", 1}, {"hello", 2}, {"aeiou", 5}, {"rhythm", 0},
	}
	for _, c := range cases {
		if got := CountVowels(c.s); got != c.want {
			t.Fatalf("CountVowels(%q) = %d, ожидалось %d", c.s, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `CountVowels(s string) int`, которая считает количество строчных гласных `a`, `e`, `i`, `o`, `u` в строке.",
		"Сигнатура: `func CountVowels(s string) int`.",
		"Перебирай строку через `for ... range`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("CountVowels", []string{"string"}, []string{"int"}),
		checkInFunc("CountVowels", func(n astNode) bool { return n.Kind == "range" }, "В функции `CountVowels` нужен `for ... range`."),
	)
}

func loopReverseTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ s, want string }{
		{"", ""}, {"go", "og"}, {"hello", "olleh"}, {"gost", "tsog"},
	}
	for _, c := range cases {
		if got := ReverseString(c.s); got != c.want {
			t.Fatalf("ReverseString(%q) = %q, ожидалось %q", c.s, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `ReverseString(s string) string`, которая возвращает строку в обратном порядке (только ASCII).",
		"Сигнатура: `func ReverseString(s string) string`.",
		"Используй цикл по строке или срезу байтов.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("ReverseString", []string{"string"}, []string{"string"}),
		checkInFunc("ReverseString", func(n astNode) bool { return n.Kind == "for" || n.Kind == "range" }, "В функции `ReverseString` нужен цикл."),
	)
}

func loopSumDigitsTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 0}, {7, 7}, {123, 6}, {9005, 14}, {99999, 45},
	}
	for _, c := range cases {
		if got := SumDigits(c.n); got != c.want {
			t.Fatalf("SumDigits(%d) = %d, ожидалось %d", c.n, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `SumDigits(n int) int`, которая возвращает сумму цифр неотрицательного числа `n` (например, для `123` — `6`).",
		"Сигнатура: `func SumDigits(n int) int`.",
		"Используй цикл `for` и операторы `/` и `%`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("SumDigits", []string{"int"}, []string{"int"}),
		checkInFunc("SumDigits", func(n astNode) bool { return n.Kind == "for" }, "В функции `SumDigits` нужен цикл `for`."),
	)
}

func loopFizzBuzzTask(r *rand.Rand) *Task {
	test := `package main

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
`
	t := baseTask(
		"Напиши функцию `FizzBuzz(n int) []string`, которая возвращает срез строк от `1` до `n`: кратные 3 — `\"Fizz\"`, кратные 5 — `\"Buzz\"`, кратные 15 — `\"FizzBuzz\"`, остальные — число строкой.",
		"Сигнатура: `func FizzBuzz(n int) []string`.",
		"Используй цикл `for` и `strconv.Itoa` для чисел.",
		"Для `n = 15` длина результата — 15.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("FizzBuzz", []string{"int"}, []string{"[]string"}),
		checkInFunc("FizzBuzz", func(n astNode) bool { return n.Kind == "for" }, "В функции `FizzBuzz` нужен цикл `for`."),
		checkCall("strconv", "Itoa", "Используй `strconv.Itoa` для преобразования числа в строку."),
	)
}

func loopMaxTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{3}, 3},
		{[]int{1, 9, 2}, 9},
		{[]int{-5, -2, -9}, -2},
	}
	for _, c := range cases {
		if got := MaxSlice(c.nums); got != c.want {
			t.Fatalf("MaxSlice(%v) = %d, ожидалось %d", c.nums, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `MaxSlice(nums []int) int`, которая возвращает максимальный элемент непустого среза, перебирая его в цикле.",
		"Сигнатура: `func MaxSlice(nums []int) int`.",
		"Гарантируется, что срез не пустой.",
		"Не используй встроенную функцию `max`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("MaxSlice", []string{"[]int"}, []string{"int"}),
		checkInFunc("MaxSlice", func(n astNode) bool { return n.Kind == "range" || n.Kind == "for" }, "В функции `MaxSlice` нужен цикл."),
	)
}
