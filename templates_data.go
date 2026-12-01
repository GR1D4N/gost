package main

import (
	"fmt"
	"math/rand"
)

// ============================== ФУНКЦИИ ==============================

func funcTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		funcAddTask,
		funcMinMaxTask,
		funcGreetTask,
		funcSwapTask,
		funcVariadicTask,
		funcDivModTask,
		funcCounterTask,
		funcApplyTask,
		funcRecursionTask,
	}
}

func funcAddTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{2, 3, 5}, {-1, 1, 0}, {0, 0, 0}, {100, -50, 50},
	}
	for _, c := range cases {
		if got := Add(c.a, c.b); got != c.want {
			t.Fatalf("Add(%d, %d) = %d, ожидалось %d", c.a, c.b, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `Add(a, b int) int`, которая возвращает сумму двух целых чисел.",
		"Сигнатура: `func Add(a, b int) int`.",
		"Верни результат через `return`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkFunc("Add", []string{"int", "int"}, []string{"int"}))
}

func funcMinMaxTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ a, b, min, max int }{
		{3, 5, 3, 5}, {5, 3, 3, 5}, {-2, -7, -7, -2}, {4, 4, 4, 4},
	}
	for _, c := range cases {
		min, max := MinMax(c.a, c.b)
		if min != c.min || max != c.max {
			t.Fatalf("MinMax(%d, %d) = (%d, %d), ожидалось (%d, %d)", c.a, c.b, min, max, c.min, c.max)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `MinMax(a, b int) (int, int)`, которая возвращает минимум и максимум из двух чисел именно в таком порядке.",
		"Сигнатура: `func MinMax(a, b int) (int, int)`.",
		"Используй `if` / `else` и два возвращаемых значения.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("MinMax", []string{"int", "int"}, []string{"int", "int"}),
		checkInFunc("MinMax", func(n astNode) bool { return n.Kind == "if" }, "В функции `MinMax` нужен `if`."),
	)
}

func funcGreetTask(r *rand.Rand) *Task {
	name := pick(r, taskStrings())
	test := fmt.Sprintf(`package main

import "testing"

func TestTask(t *testing.T) {
	cases := map[string]string{
		%q: %q,
		"Мир": "Привет, Мир!",
		"": "Привет, !",
	}
	for in, want := range cases {
		if got := Greet(in); got != want {
			t.Fatalf("Greet(%%q) = %%q, ожидалось %%q", in, got, want)
		}
	}
}
`, name, "Привет, "+name+"!")
	t := baseTask(
		"Напиши функцию `Greet(name string) string`, которая возвращает приветствие в формате `Привет, <name>!`.",
		"Сигнатура: `func Greet(name string) string`.",
		"Для пустого имени результат — `Привет, !`.",
		"Используй конкатенацию строк или `fmt.Sprintf`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkFunc("Greet", []string{"string"}, []string{"string"}))
}

func funcSwapTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	a, b := Swap("alpha", "beta")
	if a != "beta" || b != "alpha" {
		t.Fatalf("Swap(%q, %q) = (%q, %q), ожидалось (%q, %q)", "alpha", "beta", a, b, "beta", "alpha")
	}
	x, y := Swap("", "go")
	if x != "go" || y != "" {
		t.Fatalf("Swap(%q, %q) = (%q, %q), ожидалось (%q, %q)", "", "go", x, y, "go", "")
	}
}
`
	t := baseTask(
		"Напиши функцию `Swap(a, b string) (string, string)`, которая возвращает строки в обратном порядке.",
		"Сигнатура: `func Swap(a, b string) (string, string)`.",
		"Первый результат — бывший `b`, второй — бывший `a`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkFunc("Swap", []string{"string", "string"}, []string{"string", "string"}))
}

func funcVariadicTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{nil, 0},
		{[]int{5}, 5},
		{[]int{1, 2, 3}, 6},
		{[]int{-1, 1, 10}, 10},
	}
	for _, c := range cases {
		if got := SumAll(c.nums...); got != c.want {
			t.Fatalf("SumAll(%v...) = %d, ожидалось %d", c.nums, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши вариадик-функцию `SumAll(nums ...int) int`, которая возвращает сумму всех переданных чисел (или `0`, если аргументов нет).",
		"Сигнатура: `func SumAll(nums ...int) int`.",
		"Внутри перебери `nums` через `for ... range`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("SumAll", []string{"...int"}, []string{"int"}),
		checkInFunc("SumAll", func(n astNode) bool { return n.Kind == "range" }, "В функции `SumAll` нужен `for ... range`."),
	)
}

func funcDivModTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ a, b, q, r int }{
		{7, 3, 2, 1}, {10, 2, 5, 0}, {5, 7, 0, 5}, {9, 4, 2, 1},
	}
	for _, c := range cases {
		q, r := DivMod(c.a, c.b)
		if q != c.q || r != c.r {
			t.Fatalf("DivMod(%d, %d) = (%d, %d), ожидалось (%d, %d)", c.a, c.b, q, r, c.q, c.r)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `DivMod(a, b int) (int, int)`, которая возвращает частное и остаток от деления `a` на `b` (b > 0).",
		"Сигнатура: `func DivMod(a, b int) (int, int)`.",
		"Используй операторы `/` и `%`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkFunc("DivMod", []string{"int", "int"}, []string{"int", "int"}))
}

func funcCounterTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	c := MakeCounter()
	for i := 1; i <= 3; i++ {
		if got := c(); got != i {
			t.Fatalf("вызов счётчика #%d вернул %d, ожидалось %d", i, got, i)
		}
	}
	c2 := MakeCounter()
	if got := c2(); got != 1 {
		t.Fatalf("новый счётчик вернул %d, ожидалось 1", got)
	}
}
`
	t := baseTask(
		"Напиши функцию `MakeCounter() func() int`, которая возвращает функцию-счётчик. Каждый вызов счётчика увеличивает значение на 1 и возвращает его, начиная с 1. У каждого счётчика своё состояние.",
		"Сигнатура: `func MakeCounter() func() int`.",
		"Используй замыкание: литерал функции внутри `MakeCounter`.",
		"Состояние храни в локальной переменной, захваченной замыканием.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("MakeCounter", nil, []string{"func() int"}),
		checkInFunc("MakeCounter", func(n astNode) bool { return n.Kind == "funclit" }, "Внутри `MakeCounter` нужен литерал функции (замыкание)."),
	)
}

func funcApplyTask(r *rand.Rand) *Task {
	test := `package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	got := Apply([]int{1, 2, 3}, func(n int) int { return n * n })
	want := []int{1, 4, 9}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Apply(...) = %v, ожидалось %v", got, want)
	}
	got = Apply([]int{2, 4}, func(n int) int { return n + 1 })
	want = []int{3, 5}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Apply(...) = %v, ожидалось %v", got, want)
	}
}
`
	t := baseTask(
		"Напиши функцию `Apply(nums []int, f func(int) int) []int`, которая применяет функцию `f` к каждому элементу и возвращает новый срез результатов.",
		"Сигнатура: `func Apply(nums []int, f func(int) int) []int`.",
		"Не изменяй исходный срез.",
		"Вызывай переданную функцию как `f(x)`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("Apply", []string{"[]int", "func(int) int"}, []string{"[]int"}),
		checkInFunc("Apply", func(n astNode) bool { return n.Kind == "range" }, "В функции `Apply` нужен `for ... range`."),
	)
}

func funcRecursionTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct{ n, want int }{
		{0, 1}, {1, 1}, {5, 120}, {7, 5040},
	}
	for _, c := range cases {
		if got := FactorialRec(c.n); got != c.want {
			t.Fatalf("FactorialRec(%d) = %d, ожидалось %d", c.n, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши рекурсивную функцию `FactorialRec(n int) int`, которая возвращает факториал числа `n`.",
		"Сигнатура: `func FactorialRec(n int) int`.",
		"Базовый случай — `n <= 1`, верни `1`.",
		"В остальных случаях вызови `FactorialRec(n-1)` внутри функции.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("FactorialRec", []string{"int"}, []string{"int"}),
		checkRecursion("FactorialRec"),
	)
}

// ============================== СРЕЗЫ И МАССИВЫ ==============================

func sliceTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		sliceEvensTask,
		sliceSumTask,
		sliceReverseTask,
		sliceUniqueTask,
		sliceAppendUniqueTask,
		sliceTakeTask,
		sliceArraySumTask,
		sliceRemoveAtTask,
	}
}

func sliceEvensTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{[]int{-1, -2, 7}, []int{-2}},
		{[]int{1, 3, 5}, []int{}},
	}
	for _, c := range cases {
		got := Evens(c.nums)
		if len(got) != len(c.want) {
			t.Fatalf("Evens(%v) = %v, ожидалось %v", c.nums, got, c.want)
		}
		for i := range c.want {
			if got[i] != c.want[i] {
				t.Fatalf("Evens(%v) = %v, ожидалось %v", c.nums, got, c.want)
			}
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `Evens(nums []int) []int`, которая возвращает новый срез только с чётными числами.",
		"Сигнатура: `func Evens(nums []int) []int`.",
		"Сохраняй исходный порядок.",
		"Если чётных чисел нет, верни пустой срез (длины 0).",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("Evens", []string{"[]int"}, []string{"[]int"}),
		checkInFunc("Evens", func(n astNode) bool { return n.Kind == "range" }, "В функции `Evens` нужен `for ... range`."),
		checkBuiltinCall("append", "Используй `append` для сборки результата."),
	)
}

func sliceSumTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{nil, 0}, {[]int{5}, 5}, {[]int{1, 2, 3, 4}, 10}, {[]int{-1, 1, -2, 2}, 0},
	}
	for _, c := range cases {
		if got := SumSlice(c.nums); got != c.want {
			t.Fatalf("SumSlice(%v) = %d, ожидалось %d", c.nums, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `SumSlice(nums []int) int`, которая возвращает сумму элементов среза. Для пустого среза верни `0`.",
		"Сигнатура: `func SumSlice(nums []int) int`.",
		"Перебери элементы через `for ... range`.",
	)
	t.Difficulty = 1
	return withTests(t, test,
		checkFunc("SumSlice", []string{"[]int"}, []string{"int"}),
		checkInFunc("SumSlice", func(n astNode) bool { return n.Kind == "range" }, "В функции `SumSlice` нужен `for ... range`."),
	)
}

func sliceReverseTask(r *rand.Rand) *Task {
	test := `package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 3}, []int{3, 2, 1}},
		{[]int{7}, []int{7}},
		{[]int{}, []int{}},
	}
	for _, c := range cases {
		got := ReverseSlice(c.nums)
		if len(got) != len(c.want) {
			t.Fatalf("ReverseSlice(%v) = %v, ожидалось %v", c.nums, got, c.want)
		}
		for i := range c.want {
			if got[i] != c.want[i] {
				t.Fatalf("ReverseSlice(%v) = %v, ожидалось %v", c.nums, got, c.want)
			}
		}
	}
	if !reflect.DeepEqual(ReverseSlice(nil), []int{}) && len(ReverseSlice(nil)) != 0 {
		t.Fatal("ReverseSlice(nil) должен иметь длину 0")
	}
}
`
	t := baseTask(
		"Напиши функцию `ReverseSlice(nums []int) []int`, которая возвращает новый срез с элементами в обратном порядке.",
		"Сигнатура: `func ReverseSlice(nums []int) []int`.",
		"Не изменяй исходный срез.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("ReverseSlice", []string{"[]int"}, []string{"[]int"}),
		checkInFunc("ReverseSlice", func(n astNode) bool { return n.Kind == "for" || n.Kind == "range" }, "В функции `ReverseSlice` нужен цикл."),
	)
}

func sliceUniqueTask(r *rand.Rand) *Task {
	test := `package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 1, 3, 2}, []int{1, 2, 3}},
		{[]int{5, 5, 5}, []int{5}},
		{[]int{1, 1, 2, 3, 3, 3, 4}, []int{1, 2, 3, 4}},
	}
	for _, c := range cases {
		got := Unique(c.nums)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("Unique(%v) = %v, ожидалось %v", c.nums, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `Unique(nums []int) []int`, которая удаляет повторы, сохраняя порядок первого появления элементов.",
		"Сигнатура: `func Unique(nums []int) []int`.",
		"Для проверки повторов используй `map[int]bool`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("Unique", []string{"[]int"}, []string{"[]int"}),
		checkInFunc("Unique", func(n astNode) bool { return n.Kind == "range" }, "В функции `Unique` нужен `for ... range`."),
		checkMapType("map[int]bool", "Используй `map[int]bool` для отслеживания повторов."),
	)
}

func sliceAppendUniqueTask(r *rand.Rand) *Task {
	test := `package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	got := AppendUnique([]int{1, 2, 3}, 2)
	if !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("AppendUnique([1 2 3], 2) = %v, ожидалось [1 2 3]", got)
	}
	got = AppendUnique([]int{1, 2, 3}, 4)
	if !reflect.DeepEqual(got, []int{1, 2, 3, 4}) {
		t.Fatalf("AppendUnique([1 2 3], 4) = %v, ожидалось [1 2 3 4]", got)
	}
	got = AppendUnique(nil, 7)
	if !reflect.DeepEqual(got, []int{7}) {
		t.Fatalf("AppendUnique(nil, 7) = %v, ожидалось [7]", got)
	}
}
`
	t := baseTask(
		"Напиши функцию `AppendUnique(nums []int, v int) []int`, которая добавляет `v` в конец среза, только если такого значения ещё нет.",
		"Сигнатура: `func AppendUnique(nums []int, v int) []int`.",
		"Используй `append` для добавления.",
		"Если значение уже есть, верни исходный срез без изменений.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("AppendUnique", []string{"[]int", "int"}, []string{"[]int"}),
		checkBuiltinCall("append", "Используй `append` для добавления значения."),
	)
}

func sliceTakeTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	nums := []int{10, 20, 30, 40}
	got := Take(nums, 2)
	if len(got) != 2 || got[0] != 10 || got[1] != 20 {
		t.Fatalf("Take(%v, 2) = %v, ожидалось [10 20]", nums, got)
	}
	got = Take(nums, 10)
	if len(got) != 4 {
		t.Fatalf("Take(%v, 10) = %v, ожидалось 4 элемента", nums, got)
	}
	got = Take(nums, 0)
	if len(got) != 0 {
		t.Fatalf("Take(%v, 0) = %v, ожидалось 0 элементов", nums, got)
	}
}
`
	t := baseTask(
		"Напиши функцию `Take(nums []int, n int) []int`, которая возвращает первые `n` элементов среза. Если `n` больше длины — весь срез; если `n ≤ 0` — пустой срез.",
		"Сигнатура: `func Take(nums []int, n int) []int`.",
		"Используй срез `nums[:n]` и проверки границ.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("Take", []string{"[]int", "int"}, []string{"[]int"}),
		checkInFunc("Take", func(n astNode) bool { return n.Kind == "slice" }, "В функции `Take` используй срез `nums[:n]`."),
	)
}

func sliceArraySumTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	if got := SumArray([5]int{1, 2, 3, 4, 5}); got != 15 {
		t.Fatalf("SumArray([1 2 3 4 5]) = %d, ожидалось 15", got)
	}
	if got := SumArray([5]int{}); got != 0 {
		t.Fatalf("SumArray([0 0 0 0 0]) = %d, ожидалось 0", got)
	}
}
`
	t := baseTask(
		"Напиши функцию `SumArray(arr [5]int) int`, которая принимает массив из пяти целых чисел и возвращает их сумму.",
		"Сигнатура: `func SumArray(arr [5]int) int`.",
		"Перебери массив через `for ... range`.",
	)
	t.Difficulty = 1
	return withTests(t, test,
		checkFunc("SumArray", []string{"[5]int"}, []string{"int"}),
		checkInFunc("SumArray", func(n astNode) bool { return n.Kind == "range" }, "В функции `SumArray` нужен `for ... range`."),
	)
}

func sliceRemoveAtTask(r *rand.Rand) *Task {
	test := `package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	cases := []struct {
		nums []int
		i    int
		want []int
	}{
		{[]int{1, 2, 3, 4}, 1, []int{1, 3, 4}},
		{[]int{1, 2, 3}, 0, []int{2, 3}},
		{[]int{1, 2, 3}, 2, []int{1, 2}},
	}
	for _, c := range cases {
		got := RemoveAt(c.nums, c.i)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("RemoveAt(%v, %d) = %v, ожидалось %v", c.nums, c.i, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `RemoveAt(nums []int, i int) []int`, которая возвращает срез без элемента с индексом `i`. Считаем, что индекс корректный.",
		"Сигнатура: `func RemoveAt(nums []int, i int) []int`.",
		"Используй срезы и `append`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("RemoveAt", []string{"[]int", "int"}, []string{"[]int"}),
		checkBuiltinCall("append", "Используй `append` для склейки частей среза."),
	)
}

// ============================== МАПЫ ==============================

func mapTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		mapWordCountTask,
		mapCharCountTask,
		mapInvertTask,
		mapHasKeyTask,
		mapKeysTask,
		mapMergeTask,
		mapCleanupTask,
	}
}

func mapWordCountTask(r *rand.Rand) *Task {
	test := `package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	got := WordCount([]string{"go", "is", "go", "fast", "go"})
	want := map[string]int{"go": 3, "is": 1, "fast": 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("WordCount(...) = %v, ожидалось %v", got, want)
	}
	if len(WordCount(nil)) != 0 {
		t.Fatal("WordCount(nil) должен возвращать пустую мапу")
	}
}
`
	t := baseTask(
		"Напиши функцию `WordCount(words []string) map[string]int`, которая считает, сколько раз встречается каждое слово.",
		"Сигнатура: `func WordCount(words []string) map[string]int`.",
		"Создай мапу через `make`.",
		"Увеличивай счётчик через `counts[word]++`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("WordCount", []string{"[]string"}, []string{"map[string]int"}),
		checkInFunc("WordCount", func(n astNode) bool { return n.Kind == "range" }, "В функции `WordCount` нужен `for ... range`."),
		checkBuiltinCall("make", "Создай мапу через `make`."),
	)
}

func mapCharCountTask(r *rand.Rand) *Task {
	test := `package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	got := CharCount("hello")
	want := map[rune]int{'h': 1, 'e': 1, 'l': 2, 'o': 1}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CharCount(%q) = %v, ожидалось %v", "hello", got, want)
	}
	got = CharCount("")
	if len(got) != 0 {
		t.Fatalf("CharCount(%q) = %v, ожидалась пустая мапа", "", got)
	}
}
`
	t := baseTask(
		"Напиши функцию `CharCount(s string) map[rune]int`, которая считает, сколько раз встречается каждый символ (руна).",
		"Сигнатура: `func CharCount(s string) map[rune]int`.",
		"Перебирай строку через `for ... range` — так ты получаешь руны.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("CharCount", []string{"string"}, []string{"map[rune]int"}),
		checkInFunc("CharCount", func(n astNode) bool { return n.Kind == "range" }, "В функции `CharCount` нужен `for ... range`."),
	)
}

func mapInvertTask(r *rand.Rand) *Task {
	test := `package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	in := map[string]int{"a": 1, "b": 2, "c": 3}
	want := map[int]string{1: "a", 2: "b", 3: "c"}
	if got := Invert(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("Invert(%v) = %v, ожидалось %v", in, got, want)
	}
}
`
	t := baseTask(
		"Напиши функцию `Invert(m map[string]int) map[int]string`, которая меняет местами ключи и значения.",
		"Сигнатура: `func Invert(m map[string]int) map[int]string`.",
		"Считаем, что значения не повторяются.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("Invert", []string{"map[string]int"}, []string{"map[int]string"}),
		checkInFunc("Invert", func(n astNode) bool { return n.Kind == "range" }, "В функции `Invert` нужен `for ... range`."),
	)
}

func mapHasKeyTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	m := map[string]int{"a": 1, "zero": 0}
	if !HasKey(m, "zero") {
		t.Fatal("HasKey должно вернуть true для существующего ключа с нулевым значением")
	}
	if !HasKey(m, "a") {
		t.Fatal("HasKey должно вернуть true для существующего ключа")
	}
	if HasKey(m, "missing") {
		t.Fatal("HasKey должно вернуть false для отсутствующего ключа")
	}
	if HasKey(nil, "a") {
		t.Fatal("HasKey(nil, ...) должно вернуть false")
	}
}
`
	t := baseTask(
		"Напиши функцию `HasKey(m map[string]int, key string) bool`, которая проверяет наличие ключа в мапе, даже если значение равно нулю.",
		"Сигнатура: `func HasKey(m map[string]int, key string) bool`.",
		"Используй идиому `value, ok := m[key]`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("HasKey", []string{"map[string]int", "string"}, []string{"bool"}),
		checkCommaOK("Используй comma-ok: `value, ok := m[key]`."),
	)
}

func mapKeysTask(r *rand.Rand) *Task {
	test := `package main

import (
	"sort"
	"testing"
)

func TestTask(t *testing.T) {
	m := map[string]int{"b": 2, "a": 1, "c": 3}
	got := Keys(m)
	sort.Strings(got)
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("Keys(%v) = %v, ожидалось %v", m, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Keys(%v) = %v, ожидалось %v", m, got, want)
		}
	}
	if len(Keys(nil)) != 0 {
		t.Fatal("Keys(nil) должен вернуть пустой срез")
	}
}
`
	t := baseTask(
		"Напиши функцию `Keys(m map[string]int) []string`, которая возвращает срез всех ключей мапы. Порядок не важен.",
		"Сигнатура: `func Keys(m map[string]int) []string`.",
		"Создай срез и добавляй ключи через `append`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("Keys", []string{"map[string]int"}, []string{"[]string"}),
		checkInFunc("Keys", func(n astNode) bool { return n.Kind == "range" }, "В функции `Keys` нужен `for ... range`."),
		checkBuiltinCall("append", "Используй `append` для сборки ключей."),
	)
}

func mapMergeTask(r *rand.Rand) *Task {
	test := `package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	a := map[string]int{"a": 1, "b": 2}
	b := map[string]int{"b": 20, "c": 3}
	want := map[string]int{"a": 1, "b": 20, "c": 3}
	if got := Merge(a, b); !reflect.DeepEqual(got, want) {
		t.Fatalf("Merge(%v, %v) = %v, ожидалось %v", a, b, got, want)
	}
}
`
	t := baseTask(
		"Напиши функцию `Merge(a, b map[string]int) map[string]int`, которая объединяет две мапы в новую. При совпадении ключей значение из `b` перезаписывает значение из `a`.",
		"Сигнатура: `func Merge(a, b map[string]int) map[string]int`.",
		"Не изменяй исходные мапы.",
		"Используй `for ... range` по обеим мапам.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("Merge", []string{"map[string]int", "map[string]int"}, []string{"map[string]int"}),
		checkInFunc("Merge", func(n astNode) bool { return n.Kind == "range" }, "В функции `Merge` нужен `for ... range`."),
		checkBuiltinCall("make", "Создай новую мапу через `make`."),
	)
}

func mapCleanupTask(r *rand.Rand) *Task {
	test := `package main

import (
	"reflect"
	"testing"
)

func TestTask(t *testing.T) {
	m := map[string]int{"a": 1, "b": 0, "c": 3, "d": 0}
	Cleanup(m)
	want := map[string]int{"a": 1, "c": 3}
	if !reflect.DeepEqual(m, want) {
		t.Fatalf("после Cleanup мапа = %v, ожидалось %v", m, want)
	}
}
`
	t := baseTask(
		"Напиши функцию `Cleanup(m map[string]int)`, которая удаляет из мапы все ключи со значением `0`. Функция ничего не возвращает.",
		"Сигнатура: `func Cleanup(m map[string]int)`.",
		"Удаляй элементы встроенной функцией `delete`.",
		"Удалять элементы можно прямо во время `for ... range`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("Cleanup", []string{"map[string]int"}, nil),
		checkBuiltinCall("delete", "Используй `delete` для удаления ключей."),
	)
}

// небольшая заглушка, чтобы fmt не оказался неиспользованным при будущих правках
var _ = fmt.Sprintf
