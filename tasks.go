package main

import (
	crand "crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"
)

// Topic — раздел тренировки, который видит пользователь.
type Topic struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Tag         string `json:"tag"`
	Description string `json:"description"`
}

// Topics — все разделы. "all" — общая тренировка.
var Topics = []Topic{
	{ID: "all", Title: "Общая тренировка", Tag: "mix", Description: "Задания из всех разделов вперемешку — проверка на прочность."},
	{ID: "vars", Title: "Переменные и типы", Tag: "var", Description: "Объявления, константы, базовые типы и преобразования."},
	{ID: "conditions", Title: "Условия", Tag: "if", Description: "if / else, switch и логические выражения."},
	{ID: "loops", Title: "Циклы", Tag: "for", Description: "for, range, накопление значений и перебор."},
	{ID: "funcs", Title: "Функции", Tag: "func", Description: "Параметры, результаты, вариадики, замыкания и рекурсия."},
	{ID: "slices", Title: "Массивы и срезы", Tag: "[]", Description: "Срезы, массивы, append, копирование и фильтрация."},
	{ID: "maps", Title: "Мапы", Tag: "map", Description: "Создание, чтение, идиома comma-ok и перебор."},
	{ID: "structs", Title: "Структуры", Tag: "type", Description: "Поля, методы, указательные получатели и встраивание."},
	{ID: "interfaces", Title: "Интерфейсы", Tag: "iface", Description: "Контракты, реализация и type switch."},
	{ID: "pointers", Title: "Указатели", Tag: "&", Description: "Адреса, разыменование, изменение через указатель и nil."},
	{ID: "errors", Title: "Ошибки", Tag: "err", Description: "error, sentinel-ошибки, обёртывание и свои типы."},
	{ID: "concurrency", Title: "Горутины и каналы", Tag: "go", Description: "Горутины, каналы, select и sync."},
}

// Task — задание. Поля с маленькой буквы не уходят в JSON:
// тесты и проверки остаются на сервере.
type Task struct {
	Topic        string   `json:"topic"`
	TopicTitle   string   `json:"topicTitle"`
	TopicTag     string   `json:"topicTag"`
	Seed         int64    `json:"seed"`
	Prompt       string   `json:"prompt"`
	Requirements []string `json:"requirements"`
	Starter      string   `json:"starter"`
	Difficulty   int      `json:"difficulty"`

	testSrc   string
	checks    []checkFn
	skipBuild bool
	race      bool
}

type checkFn func(*checkCtx) []string

// generators: для каждой темы — набор генераторов заданий.
// Генератор получает свой rand, поэтому задание воспроизводимо по seed.
var generators = map[string]func(*rand.Rand) []func(*rand.Rand) *Task{
	"vars":        varTasks,
	"conditions":  conditionTasks,
	"loops":       loopTasks,
	"funcs":       funcTasks,
	"slices":      sliceTasks,
	"maps":        mapTasks,
	"structs":     structTasks,
	"interfaces":  interfaceTasks,
	"pointers":    pointerTasks,
	"errors":      errorTasks,
	"concurrency": concurrencyTasks,
}

func validTopic(id string) bool {
	if id == "all" {
		return true
	}
	for _, t := range Topics {
		if t.ID == id {
			return true
		}
	}
	return false
}

func topicByID(id string) Topic {
	for _, t := range Topics {
		if t.ID == id {
			return t
		}
	}
	return Topic{ID: id, Title: id, Tag: id}
}

// genTask детерминированно строит задание по теме и seed.
func genTask(topic string, seed int64) *Task {
	genSet := generators[topic]
	if genSet == nil {
		return nil
	}
	r := rand.New(rand.NewSource(seed))
	gens := genSet(r)
	if len(gens) == 0 {
		return nil
	}
	t := gens[r.Intn(len(gens))](r)
	if t == nil {
		return nil
	}
	meta := topicByID(topic)
	t.Topic = meta.ID
	t.TopicTitle = meta.Title
	t.TopicTag = meta.Tag
	t.Seed = seed
	if t.Starter == "" {
		t.Starter = "package main\n\n"
	}
	if t.Difficulty == 0 {
		t.Difficulty = 2
	}
	return t
}

func randomSeed() int64 {
	var b [8]byte
	if _, err := crand.Read(b[:]); err == nil {
		// 53 бита — максимум, который JavaScript хранит без потери точности.
		return int64(binary.LittleEndian.Uint64(b[:]) & ((1 << 53) - 1))
	}
	return time.Now().UnixNano() & ((1 << 53) - 1)
}

// BuildSession собирает сессию без одинаковых формулировок.
func BuildSession(topic string, size int) ([]*Task, error) {
	if !validTopic(topic) {
		return nil, errors.New("неизвестная тема тренировки")
	}
	if size < 1 || size > 30 {
		return nil, errors.New("некорректное количество заданий")
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	var order []string
	if topic == "all" {
		pool := make([]string, 0, len(Topics)-1)
		for _, t := range Topics {
			if t.ID != "all" {
				pool = append(pool, t.ID)
			}
		}
		for len(order) < size {
			r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
			order = append(order, pool...)
		}
		order = order[:size]
	} else {
		for i := 0; i < size; i++ {
			order = append(order, topic)
		}
	}

	seen := map[string]bool{}
	out := make([]*Task, 0, size)
	for _, tp := range order {
		var picked *Task
		for attempt := 0; attempt < 40; attempt++ {
			candidate := genTask(tp, randomSeed())
			if candidate == nil {
				continue
			}
			if !seen[candidate.Prompt] {
				picked = candidate
				break
			}
			if picked == nil {
				picked = candidate
			}
		}
		if picked == nil {
			return nil, fmt.Errorf("не удалось сгенерировать задание для темы %s", tp)
		}
		seen[picked.Prompt] = true
		out = append(out, picked)
	}
	return out, nil
}

// ---------- helpers для генераторов ----------

func pick[T any](r *rand.Rand, items []T) T {
	return items[r.Intn(len(items))]
}

func between(r *rand.Rand, min, max int) int {
	return min + r.Intn(max-min+1)
}

func quote(s string) string {
	return fmt.Sprintf("%q", s)
}

func baseTask(prompt string, reqs ...string) *Task {
	return &Task{Prompt: prompt, Requirements: reqs}
}

func withTests(t *Task, test string, checks ...checkFn) *Task {
	t.testSrc = test
	t.checks = append(t.checks, checks...)
	return t
}

func taskNames() []string {
	return []string{"count", "total", "score", "level", "retries", "limit", "attempts", "offset"}
}

func taskStrings() []string {
	return []string{"Gopher", "Ada", "Linus", "Grace", "Dennis", "Rob", "Ken", "Margaret"}
}

func joinComma(items []string) string {
	return strings.Join(items, ", ")
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
