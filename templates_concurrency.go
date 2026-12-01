package main

import "math/rand"

// ============================== ГОРУТИНЫ И КАНАЛЫ ==============================

func concurrencyTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		concSumTask,
		concGenerateTask,
		concMergeTask,
		concCounterTask,
		concTimeoutTask,
	}
}

func concSumTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = i + 1
	}
	if got := SumConcurrent(nums); got != 500500 {
		t.Fatalf("SumConcurrent(1..1000) = %d, ожидалось 500500", got)
	}
	if got := SumConcurrent(nil); got != 0 {
		t.Fatalf("SumConcurrent(nil) = %d, ожидалось 0", got)
	}
}
`
	t := baseTask(
		"Напиши функцию `SumConcurrent(nums []int) int`, которая считает сумму элементов среза, запустив хотя бы одну горутину и передав результат через канал.",
		"Сигнатура: `func SumConcurrent(nums []int) int`.",
		"Используй `go` для запуска горутины.",
		"Результат должен приходить через канал, созданный через `make(chan ...)`.",
		"Для пустого среза верни `0`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("SumConcurrent", []string{"[]int"}, []string{"int"}),
		checkInFunc("SumConcurrent", func(n astNode) bool { return n.Kind == "go" }, "В функции `SumConcurrent` нужен запуск горутины через `go`."),
		checkInFunc("SumConcurrent", func(n astNode) bool { return n.Kind == "chan" }, "В функции `SumConcurrent` нужен канал."),
	)
}

func concGenerateTask(r *rand.Rand) *Task {
	test := `package main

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
`
	t := baseTask(
		"Напиши функцию `Generate(n int) <-chan int`, которая возвращает канал только для чтения и асинхронно отправляет в него числа от `0` до `n-1`, после чего закрывает канал.",
		"Сигнатура: `func Generate(n int) <-chan int`.",
		"Запусти горутину через `go`.",
		"Закрой канал через `close`, чтобы `range` завершился.",
		"Отправляй значения через `ch <- v`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("Generate", []string{"int"}, []string{"<-chan int"}),
		checkInFunc("Generate", func(n astNode) bool { return n.Kind == "go" }, "В функции `Generate` нужен запуск горутины через `go`."),
		checkInFunc("Generate", func(n astNode) bool { return n.Kind == "chan" }, "В функции `Generate` нужен канал."),
	)
}

func concMergeTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	a := make(chan int, 3)
	a <- 1
	a <- 2
	close(a)
	b := make(chan int, 3)
	b <- 3
	b <- 4
	close(b)

	seen := map[int]bool{}
	for v := range Merge(a, b) {
		seen[v] = true
	}
	for _, v := range []int{1, 2, 3, 4} {
		if !seen[v] {
			t.Fatalf("в результате Merge нет значения %d", v)
		}
	}
	if len(seen) != 4 {
		t.Fatalf("Merge вернул лишние значения: %v", seen)
	}
}
`
	t := baseTask(
		"Напиши функцию `Merge(a, b <-chan int) <-chan int`, которая возвращает один канал со всеми значениями из `a` и `b`. Канал результата должен закрыться, когда закроются оба входных.",
		"Сигнатура: `func Merge(a, b <-chan int) <-chan int`.",
		"Используй горутины (`go`) и `waitgroup` или два фоновых чтения.",
		"Закрой результат через `close` после завершения обоих источников.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("Merge", []string{"<-chan int", "<-chan int"}, []string{"<-chan int"}),
		checkInFunc("Merge", func(n astNode) bool { return n.Kind == "go" }, "В функции `Merge` нужен запуск горутины через `go`."),
		checkInFunc("Merge", func(n astNode) bool { return n.Kind == "chan" }, "В функции `Merge` нужен канал."),
	)
}

func concCounterTask(r *rand.Rand) *Task {
	test := `package main

import (
	"sync"
	"testing"
)

func TestTask(t *testing.T) {
	var c SafeCounter
	var wg sync.WaitGroup
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc()
		}()
	}
	wg.Wait()
	if got := c.Value(); got != 200 {
		t.Fatalf("после 200 конкурентных Inc() Value() = %d, ожидалось 200", got)
	}
}
`
	t := baseTask(
		"Определи потокобезопасный счётчик: структуру `SafeCounter` с полями `mu sync.Mutex` и `value int`, метод `Inc()` с указательным получателем и метод `Value() int`.",
		"Поле `mu` имеет тип `sync.Mutex`, поле `value` — `int`.",
		"`Inc` должен блокировать мьютекс через `mu.Lock()` / `defer mu.Unlock()`.",
		"`Inc` и `Value` используют указательный получатель `*SafeCounter`.",
	)
	t.Difficulty = 3
	ptr := true
	t.race = true
	return withTests(t, test,
		checkStruct("SafeCounter", map[string]string{"mu": "sync.Mutex", "value": "int"}),
		checkMethod("SafeCounter", "Inc", nil, nil, &ptr),
		checkMethod("SafeCounter", "Value", nil, []string{"int"}, &ptr),
	)
}

func concTimeoutTask(r *rand.Rand) *Task {
	test := `package main

import (
	"testing"
	"time"
)

func TestTask(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 7
	v, ok := ReceiveWithTimeout(ch, time.Second)
	if !ok || v != 7 {
		t.Fatalf("ReceiveWithTimeout с готовым каналом = (%d, %v), ожидалось (7, true)", v, ok)
	}

	empty := make(chan int)
	v, ok = ReceiveWithTimeout(empty, 10*time.Millisecond)
	if ok {
		t.Fatalf("ReceiveWithTimeout с пустым каналом = (%d, true), ожидалось (0, false)", v)
	}
}
`
	t := baseTask(
		"Напиши функцию `ReceiveWithTimeout(ch <-chan int, d time.Duration) (int, bool)`, которая ждёт значение из канала не дольше `d`. Если значение пришло — верни его и `true`, если сработал таймаут — `0, false`.",
		"Сигнатура: `func ReceiveWithTimeout(ch <-chan int, d time.Duration) (int, bool)`.",
		"Используй `select` с двумя ветками.",
		"В ветке таймаута используй `time.After(d)`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("ReceiveWithTimeout", []string{"<-chan int", "time.Duration"}, []string{"int", "bool"}),
		checkInFunc("ReceiveWithTimeout", func(n astNode) bool { return n.Kind == "select" }, "В функции `ReceiveWithTimeout` нужен `select`."),
		checkCall("time", "After", "Используй `time.After` для таймаута."),
	)
}
