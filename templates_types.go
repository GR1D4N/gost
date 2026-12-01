package main

import (
	"fmt"
	"math/rand"
)

// ============================== СТРУКТУРЫ ==============================

func structTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		structUserTask,
		structRectangleTask,
		structCounterTask,
		structPointTask,
		structEmbedTask,
		structBookTask,
		structConstructorTask,
		structPersonTask,
	}
}

func structUserTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	u := User{Name: "Ada", Age: 36}
	if u.Name != "Ada" {
		t.Fatalf("User.Name = %q, ожидалось %q", u.Name, "Ada")
	}
	if u.Age != 36 {
		t.Fatalf("User.Age = %d, ожидалось 36", u.Age)
	}
}
`
	t := baseTask(
		"Определи структуру `User` с двумя экспортируемыми полями: `Name` типа `string` и `Age` типа `int`.",
		"Имя типа — `User`.",
		"Поле `Name` имеет тип `string`.",
		"Поле `Age` имеет тип `int`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkStruct("User", map[string]string{"Name": "string", "Age": "int"}))
}

func structRectangleTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	r := Rectangle{Width: 5, Height: 3}
	if got := r.Area(); got != 15 {
		t.Fatalf("Rectangle{5, 3}.Area() = %v, ожидалось 15", got)
	}
}
`
	t := baseTask(
		"Определи структуру `Rectangle` с полями `Width` и `Height` типа `float64` и метод `Area() float64`, возвращающий площадь.",
		"Структура называется `Rectangle`.",
		"Поля `Width` и `Height` имеют тип `float64`.",
		"Метод `Area` принимает только получатель и возвращает `float64`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkStruct("Rectangle", map[string]string{"Width": "float64", "Height": "float64"}),
		checkMethod("Rectangle", "Area", nil, []string{"float64"}, nil),
	)
}

func structCounterTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	var c Counter
	c.Increment()
	c.Increment()
	if got := c.Value(); got != 2 {
		t.Fatalf("после двух Increment() Value() = %d, ожидалось 2", got)
	}
}
`
	t := baseTask(
		"Определи структуру `Counter` с неэкспортируемым полем `count int` и двумя методами: `Increment()` с указательным получателем и `Value() int`, возвращающим текущее значение.",
		"Поле называется `count` и имеет тип `int`.",
		"`Increment` должен иметь получатель `*Counter`, чтобы изменять счётчик.",
		"`Value` возвращает `int`.",
	)
	t.Difficulty = 3
	ptr := true
	return withTests(t, test,
		checkStruct("Counter", map[string]string{"count": "int"}),
		checkMethod("Counter", "Increment", nil, nil, &ptr),
		checkMethod("Counter", "Value", nil, []string{"int"}, nil),
	)
}

func structPointTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	p := Point{X: 1, Y: 2}
	p.Move(3, 4)
	if p.X != 4 || p.Y != 6 {
		t.Fatalf("после Move(3, 4) точка = (%d, %d), ожидалось (4, 6)", p.X, p.Y)
	}
}
`
	t := baseTask(
		"Определи структуру `Point` с полями `X` и `Y` типа `int` и метод `Move(dx, dy int)` с указательным получателем, который прибавляет смещение к координатам.",
		"Поля `X` и `Y` имеют тип `int`.",
		"`Move` принимает два `int` и ничего не возвращает.",
		"Получатель метода — `*Point`.",
	)
	t.Difficulty = 2
	ptr := true
	return withTests(t, test,
		checkStruct("Point", map[string]string{"X": "int", "Y": "int"}),
		checkMethod("Point", "Move", []string{"int", "int"}, nil, &ptr),
	)
}

func structEmbedTask(r *rand.Rand) *Task {
	test := `package main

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
`
	t := baseTask(
		"Определи структуру `User` с полями `Name string` и `Age int`, а затем структуру `Employee`, которая встраивает `User` и добавляет поле `Salary int`.",
		"`User` содержит `Name string` и `Age int`.",
		"`Employee` содержит встроенное поле `User` (без имени поля).",
		"`Employee` содержит поле `Salary int`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkStruct("User", map[string]string{"Name": "string", "Age": "int"}),
		checkStruct("Employee", map[string]string{"Salary": "int"}),
		checkEmbedded("Employee", "User"),
	)
}

func structBookTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	old := Book{Title: "The Go Programming Language", Author: "Donovan", Year: 2015}
	if old.IsClassic() {
		t.Fatal("книга 2015 года не должна считаться классикой")
	}
	classic := Book{Title: "The C Programming Language", Author: "Kernighan", Year: 1940}
	if !classic.IsClassic() {
		t.Fatal("книга 1940 года должна считаться классикой")
	}
}
`
	t := baseTask(
		"Определи структуру `Book` с полями `Title string`, `Author string` и `Year int`, а также метод `IsClassic() bool`, который возвращает `true`, если книга издана раньше 1950 года.",
		"Все три поля экспортируемые и имеют указанные типы.",
		"`IsClassic` использует получатель-значение или указатель и возвращает `bool`.",
		"Порог — строго `Year < 1950`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkStruct("Book", map[string]string{"Title": "string", "Author": "string", "Year": "int"}),
		checkMethod("Book", "IsClassic", nil, []string{"bool"}, nil),
	)
}

func structConstructorTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	u := NewUser("Grace", 45)
	if u.Name != "Grace" || u.Age != 45 {
		t.Fatalf("NewUser(%q, %d) = %+v", "Grace", 45, u)
	}
}
`
	t := baseTask(
		"Определи структуру `User` с полями `Name string` и `Age int` и функцию-конструктор `NewUser(name string, age int) User`, которая возвращает заполненную структуру.",
		"`User` содержит поля `Name string` и `Age int`.",
		"Сигнатура: `func NewUser(name string, age int) User`.",
		"Не возвращай указатель — именно значение `User`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkStruct("User", map[string]string{"Name": "string", "Age": "int"}),
		checkFunc("NewUser", []string{"string", "int"}, []string{"User"}),
	)
}

func structPersonTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	p := Person{FirstName: "Ada", LastName: "Lovelace"}
	if got := p.FullName(); got != "Ada Lovelace" {
		t.Fatalf("FullName() = %q, ожидалось %q", got, "Ada Lovelace")
	}
}
`
	t := baseTask(
		"Определи структуру `Person` с полями `FirstName string` и `LastName string` и метод `FullName() string`, который возвращает имя и фамилию через пробел.",
		"Оба поля экспортируемые.",
		"`FullName` не принимает аргументов и возвращает `string`.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkStruct("Person", map[string]string{"FirstName": "string", "LastName": "string"}),
		checkMethod("Person", "FullName", nil, []string{"string"}, nil),
	)
}

// ============================== ИНТЕРФЕЙСЫ ==============================

func interfaceTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		ifaceShapeTask,
		ifaceAnimalTask,
		ifaceTotalAreaTask,
		ifaceDescribeTask,
		ifaceStorageTask,
	}
}

func ifaceShapeTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

type gostTestShape struct{}

func (gostTestShape) Area() float64 { return 3 }

var _ Shape = gostTestShape{}

func TestTask(t *testing.T) {
	var s Shape = gostTestShape{}
	if got := s.Area(); got != 3 {
		t.Fatalf("Area() = %v, ожидалось 3", got)
	}
}
`
	t := baseTask(
		"Определи интерфейс `Shape` с единственным методом `Area() float64`.",
		"Имя интерфейса — `Shape`.",
		"Метод называется `Area`, не принимает аргументов и возвращает `float64`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkInterface("Shape", map[string]string{"Area": "Area() float64"}))
}

func ifaceAnimalTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	if got := MakeSound(Dog{}); got != "Woof!" {
		t.Fatalf("MakeSound(Dog{}) = %q, ожидалось %q", got, "Woof!")
	}
	if got := MakeSound(Cat{}); got != "Meow!" {
		t.Fatalf("MakeSound(Cat{}) = %q, ожидалось %q", got, "Meow!")
	}
}
`
	t := baseTask(
		"Определи интерфейс `Animal` с методом `Sound() string`. Затем определи структуры `Dog` и `Cat`, реализующие этот интерфейс, и функцию `MakeSound(a Animal) string`, возвращающую звук животного.",
		"`Dog.Sound()` возвращает `\"Woof!\"`, `Cat.Sound()` — `\"Meow!\"`.",
		"`MakeSound` принимает `Animal` и возвращает `string`.",
		"Структуры `Dog` и `Cat` могут быть пустыми.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkInterface("Animal", map[string]string{"Sound": "Sound() string"}),
		checkTypeExists("Dog"),
		checkTypeExists("Cat"),
		checkMethod("Dog", "Sound", nil, []string{"string"}, nil),
		checkMethod("Cat", "Sound", nil, []string{"string"}, nil),
		checkFunc("MakeSound", []string{"Animal"}, []string{"string"}),
	)
}

func ifaceTotalAreaTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	shapes := []Shape{
		Rectangle{Width: 2, Height: 3},
		Rectangle{Width: 4, Height: 5},
	}
	if got := TotalArea(shapes); got != 26 {
		t.Fatalf("TotalArea(...) = %v, ожидалось 26", got)
	}
	if got := TotalArea(nil); got != 0 {
		t.Fatalf("TotalArea(nil) = %v, ожидалось 0", got)
	}
}
`
	t := baseTask(
		"Определи интерфейс `Shape` с методом `Area() float64`, структуру `Rectangle` с полями `Width` и `Height` типа `float64`, реализующую `Shape`, и функцию `TotalArea(shapes []Shape) float64`, суммирующую площади.",
		"`Rectangle.Area()` возвращает произведение ширины и высоты.",
		"`TotalArea` перебирает срез и суммирует `Area()` каждого элемента.",
		"Для пустого среза верни `0`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkInterface("Shape", map[string]string{"Area": "Area() float64"}),
		checkStruct("Rectangle", map[string]string{"Width": "float64", "Height": "float64"}),
		checkMethod("Rectangle", "Area", nil, []string{"float64"}, nil),
		checkFunc("TotalArea", []string{"[]Shape"}, []string{"float64"}),
	)
}

func ifaceDescribeTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{42, "int"}, {"go", "string"}, {3.14, "other"}, {true, "other"},
	}
	for _, c := range cases {
		if got := Describe(c.v); got != c.want {
			t.Fatalf("Describe(%v) = %q, ожидалось %q", c.v, got, c.want)
		}
	}
}
`
	t := baseTask(
		"Напиши функцию `Describe(v any) string`, которая с помощью type switch возвращает `\"int\"` для целых чисел, `\"string\"` для строк и `\"other\"` для всего остального.",
		"Сигнатура: `func Describe(v any) string`.",
		"Используй type switch: `switch v.(type)`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("Describe", []string{"any"}, []string{"string"}),
		checkInFunc("Describe", func(n astNode) bool { return n.Kind == "typeswitch" }, "В функции `Describe` нужен type switch."),
	)
}

func ifaceStorageTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	st := &MapStorage{data: map[string]string{}}
	st.Set("lang", "go")
	if got, ok := st.Get("lang"); !ok || got != "go" {
		t.Fatalf("Get(%q) = (%q, %v), ожидалось (%q, true)", "lang", got, ok, "go")
	}
	if _, ok := st.Get("missing"); ok {
		t.Fatal("Get для отсутствующего ключа должен вернуть false")
	}
	st.Set("lang", "rust")
	if got, _ := st.Get("lang"); got != "rust" {
		t.Fatalf("после перезаписи Get(%q) = %q, ожидалось %q", "lang", got, "rust")
	}
	var _ Storage = st
}
`
	t := baseTask(
		"Определи интерфейс `Storage` с методами `Get(key string) (string, bool)` и `Set(key, value string)`, а также структуру `MapStorage` с полем `data map[string]string`, реализующую этот интерфейс через указательный получатель.",
		"Поле структуры называется `data` и имеет тип `map[string]string`.",
		"`Set` записывает значение в мапу (саму мапу создавать не нужно — она передаётся при инициализации).",
		"`Get` возвращает значение и признак наличия ключа.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkInterface("Storage", map[string]string{
			"Get": "Get(string) (string, bool)",
			"Set": "Set(string, string)",
		}),
		checkStruct("MapStorage", map[string]string{"data": "map[string]string"}),
		checkMethod("MapStorage", "Get", []string{"string"}, []string{"string", "bool"}, nil),
		checkMethod("MapStorage", "Set", []string{"string", "string"}, nil, nil),
	)
}

// ============================== УКАЗАТЕЛИ ==============================

func pointerTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		ptrIncrementTask,
		ptrSwapTask,
		ptrZeroTask,
		ptrNewIntTask,
		ptrSafeDerefTask,
		ptrDoubleTask,
	}
}

func ptrIncrementTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	x := 5
	Increment(&x)
	if x != 6 {
		t.Fatalf("после Increment(&x) x = %d, ожидалось 6", x)
	}
	y := -2
	Increment(&y)
	if y != -1 {
		t.Fatalf("после Increment(&y) y = %d, ожидалось -1", y)
	}
}
`
	t := baseTask(
		"Напиши функцию `Increment(p *int)`, которая увеличивает значение по указателю на 1.",
		"Сигнатура: `func Increment(p *int)`.",
		"Измени значение через разыменование: `*p = ...`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkFunc("Increment", []string{"*int"}, nil))
}

func ptrSwapTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	a, b := 1, 2
	Swap(&a, &b)
	if a != 2 || b != 1 {
		t.Fatalf("после Swap a = %d, b = %d, ожидалось a = 2, b = 1", a, b)
	}
}
`
	t := baseTask(
		"Напиши функцию `Swap(a, b *int)`, которая меняет значения двух переменных местами через указатели.",
		"Сигнатура: `func Swap(a, b *int)`.",
		"Используй разыменование `*a` и `*b`.",
	)
	t.Difficulty = 2
	return withTests(t, test, checkFunc("Swap", []string{"*int", "*int"}, nil))
}

func ptrZeroTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	x := 42
	SetToZero(&x)
	if x != 0 {
		t.Fatalf("после SetToZero x = %d, ожидалось 0", x)
	}
}
`
	t := baseTask(
		"Напиши функцию `SetToZero(p *int)`, которая записывает `0` по указателю.",
		"Сигнатура: `func SetToZero(p *int)`.",
		"Присвой значение через `*p`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkFunc("SetToZero", []string{"*int"}, nil))
}

func ptrNewIntTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	p := NewInt(42)
	if p == nil {
		t.Fatal("NewInt вернул nil")
	}
	if *p != 42 {
		t.Fatalf("*NewInt(42) = %d, ожидалось 42", *p)
	}
}
`
	t := baseTask(
		"Напиши функцию `NewInt(v int) *int`, которая возвращает указатель на новую переменную со значением `v`.",
		"Сигнатура: `func NewInt(v int) *int`.",
		"Верни адрес локальной переменной через `&`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkFunc("NewInt", []string{"int"}, []string{"*int"}))
}

func ptrSafeDerefTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	if got := SafeDeref(nil); got != 0 {
		t.Fatalf("SafeDeref(nil) = %d, ожидалось 0", got)
	}
	v := 41
	if got := SafeDeref(&v); got != 41 {
		t.Fatalf("SafeDeref(&41) = %d, ожидалось 41", got)
	}
}
`
	t := baseTask(
		"Напиши функцию `SafeDeref(p *int) int`, которая возвращает значение по указателю, а для `nil` возвращает `0`.",
		"Сигнатура: `func SafeDeref(p *int) int`.",
		"Проверь `p == nil` перед разыменованием.",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("SafeDeref", []string{"*int"}, []string{"int"}),
		checkInFunc("SafeDeref", func(n astNode) bool { return n.Kind == "if" }, "В функции `SafeDeref` нужна проверка на `nil` через `if`."),
	)
}

func ptrDoubleTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	x := 7
	Double(&x)
	if x != 14 {
		t.Fatalf("после Double(&x) x = %d, ожидалось 14", x)
	}
}
`
	t := baseTask(
		"Напиши функцию `Double(p *int)`, которая удваивает значение по указателю.",
		"Сигнатура: `func Double(p *int)`.",
		"Измени значение через `*p`.",
	)
	t.Difficulty = 1
	return withTests(t, test, checkFunc("Double", []string{"*int"}, nil))
}

// ============================== ОШИБКИ ==============================

func errorTasks(r *rand.Rand) []func(*rand.Rand) *Task {
	return []func(*rand.Rand) *Task{
		errDivideTask,
		errParseTask,
		errSentinelTask,
		errCustomTask,
		errWrapTask,
	}
}

func errDivideTask(r *rand.Rand) *Task {
	test := `package main

import (
	"math"
	"testing"
)

func TestTask(t *testing.T) {
	got, err := Divide(10, 4)
	if err != nil {
		t.Fatalf("Divide(10, 4) вернула ошибку: %v", err)
	}
	if math.Abs(got-2.5) > 1e-9 {
		t.Fatalf("Divide(10, 4) = %v, ожидалось 2.5", got)
	}
	if _, err := Divide(1, 0); err == nil {
		t.Fatal("Divide(1, 0) должна вернуть ошибку")
	}
}
`
	t := baseTask(
		"Напиши функцию `Divide(a, b float64) (float64, error)`, которая делит `a` на `b`. Если `b == 0`, верни `0` и ошибку, созданную через `errors.New`.",
		"Сигнатура: `func Divide(a, b float64) (float64, error)`.",
		"При делении на ноль верни ненулевую ошибку.",
		"Используй `errors.New` (импортируй `errors`).",
	)
	t.Difficulty = 2
	return withTests(t, test,
		checkFunc("Divide", []string{"float64", "float64"}, []string{"float64", "error"}),
		checkCall("errors", "New", "Используй `errors.New` для создания ошибки."),
	)
}

func errParseTask(r *rand.Rand) *Task {
	test := `package main

import "testing"

func TestTask(t *testing.T) {
	n, err := ParsePositive("42")
	if err != nil || n != 42 {
		t.Fatalf("ParsePositive(%q) = (%d, %v), ожидалось (42, nil)", "42", n, err)
	}
	if _, err := ParsePositive("0"); err == nil {
		t.Fatal("ParsePositive(\"0\") должна вернуть ошибку")
	}
	if _, err := ParsePositive("-5"); err == nil {
		t.Fatal("ParsePositive(\"-5\") должна вернуть ошибку")
	}
	if _, err := ParsePositive("abc"); err == nil {
		t.Fatal("ParsePositive(\"abc\") должна вернуть ошибку")
	}
}
`
	t := baseTask(
		"Напиши функцию `ParsePositive(s string) (int, error)`, которая преобразует строку в число через `strconv.Atoi` и возвращает ошибку, если число не положительное или преобразование не удалось.",
		"Сигнатура: `func ParsePositive(s string) (int, error)`.",
		"Используй `strconv.Atoi` и проверку `n <= 0`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("ParsePositive", []string{"string"}, []string{"int", "error"}),
		checkCall("strconv", "Atoi", "Используй `strconv.Atoi` для преобразования строки в число."),
	)
}

func errSentinelTask(r *rand.Rand) *Task {
	test := `package main

import (
	"errors"
	"testing"
)

func TestTask(t *testing.T) {
	idx, err := Find([]int{4, 8, 15}, 8)
	if err != nil || idx != 1 {
		t.Fatalf("Find(...8) = (%d, %v), ожидалось (1, nil)", idx, err)
	}
	idx, err = Find([]int{4, 8, 15}, 99)
	if idx != -1 {
		t.Fatalf("Find(...99) вернула индекс %d, ожидалось -1", idx)
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Find(...99) вернула %v, ожидалось ErrNotFound", err)
	}
}
`
	t := baseTask(
		"Объяви sentinel-ошибку `ErrNotFound` через `errors.New` и напиши функцию `Find(nums []int, target int) (int, error)`, которая возвращает индекс первого вхождения или `-1, ErrNotFound`.",
		"`ErrNotFound` — переменная пакета типа `error`.",
		"Сигнатура: `func Find(nums []int, target int) (int, error)`.",
		"Если элемент не найден, верни именно `ErrNotFound`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("Find", []string{"[]int", "int"}, []string{"int", "error"}),
		checkVarExists("ErrNotFound", "error", "Объяви переменную `ErrNotFound` типа `error`."),
	)
}

func errCustomTask(r *rand.Rand) *Task {
	test := `package main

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
`
	t := baseTask(
		"Определи тип ошибки `ValidationError` с полем `Field string` и методом `Error() string`. Напиши функцию `Validate(age int) error`, которая возвращает `*ValidationError` с `Field: \"age\"`, если возраст отрицательный.",
		"`ValidationError` должен реализовывать интерфейс `error`.",
		"Сигнатура: `func Validate(age int) error`.",
		"Для неотрицательного возраста верни `nil`.",
		"Возвращай именно указатель `*ValidationError`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkStruct("ValidationError", map[string]string{"Field": "string"}),
		checkMethod("ValidationError", "Error", nil, []string{"string"}, nil),
		checkFunc("Validate", []string{"int"}, []string{"error"}),
	)
}

func errWrapTask(r *rand.Rand) *Task {
	test := `package main

import (
	"errors"
	"testing"
)

func TestTask(t *testing.T) {
	wrapped := WrapError(ErrInvalid)
	if wrapped == nil {
		t.Fatal("WrapError вернула nil")
	}
	if !errors.Is(wrapped, ErrInvalid) {
		t.Fatalf("errors.Is(WrapError(ErrInvalid), ErrInvalid) = false; ошибка не обёрнута через %%w")
	}
	if wrapped.Error() == ErrInvalid.Error() {
		t.Fatal("обёрнутая ошибка должна содержать дополнительный контекст")
	}
}
`
	t := baseTask(
		"Объяви ошибку `ErrInvalid = errors.New(\"invalid input\")` и функцию `WrapError(err error) error`, которая оборачивает ошибку через `fmt.Errorf` с глаголом `%w` и добавляет контекст.",
		"`ErrInvalid` — переменная пакета типа `error`.",
		"Сигнатура: `func WrapError(err error) error`.",
		"Используй формат вида `fmt.Errorf(\"operation failed: %w\", err)`.",
		"`errors.Is(WrapError(ErrInvalid), ErrInvalid)` должно быть `true`.",
	)
	t.Difficulty = 3
	return withTests(t, test,
		checkFunc("WrapError", []string{"error"}, []string{"error"}),
		checkVarExists("ErrInvalid", "error", "Объяви переменную `ErrInvalid` типа `error`."),
		checkFormatW("Используй глагол `%w` в `fmt.Errorf`, чтобы сохранить цепочку ошибок."),
	)
}

var _ = fmt.Sprintf
