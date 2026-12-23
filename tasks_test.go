package main

import (
	"math/rand"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func mustRegistry(t *testing.T) *Registry {
	t.Helper()
	reg, err := loadRegistry("")
	if err != nil {
		t.Fatalf("не удалось загрузить встроенные задания: %v", err)
	}
	return reg
}

func TestEmbeddedRegistryLoads(t *testing.T) {
	reg := mustRegistry(t)

	if got := len(reg.Topics()); got < 13 {
		t.Fatalf("разделов: %d, ожидалось не меньше 13", got)
	}
	if !reg.ValidTopic("mixed") {
		t.Fatal("режим mixed должен существовать")
	}
	if reg.ValidTopic("nope") {
		t.Fatal("неизвестный раздел не должен считаться валидным")
	}
	if got := reg.taskCount(); got < 159 {
		t.Fatalf("заданий: %d, ожидалось не меньше 159", got)
	}

	for _, topic := range reg.Topics() {
		if topic.ID == "mixed" {
			continue
		}
		if len(reg.byTopic[topic.ID]) == 0 {
			t.Fatalf("в разделе %s нет заданий", topic.ID)
		}
	}
}

func TestEveryTemplateIsReady(t *testing.T) {
	reg := mustRegistry(t)

	for topic, templates := range reg.byTopic {
		for _, tmpl := range templates {
			if strings.TrimSpace(tmpl.prompt) == "" {
				t.Fatalf("%s/%s: пустой prompt", topic, tmpl.id)
			}
			if len(tmpl.requirements) == 0 {
				t.Fatalf("%s/%s: пустые requirements", topic, tmpl.id)
			}
			switch tmpl.kind {
			case taskTypeCode:
				if len(tmpl.checks) == 0 {
					t.Fatalf("%s/%s: нет проверок", topic, tmpl.id)
				}
			case taskTypeQuiz:
				if len(tmpl.options) < 2 || len(tmpl.correct) == 0 {
					t.Fatalf("%s/%s: некорректный quiz", topic, tmpl.id)
				}
			case taskTypeText:
				if len(tmpl.answers) == 0 {
					t.Fatalf("%s/%s: нет допустимых ответов", topic, tmpl.id)
				}
			default:
				t.Fatalf("%s/%s: неизвестный тип %q", topic, tmpl.id, tmpl.kind)
			}
			if tmpl.difficulty < 1 || tmpl.difficulty > 5 {
				t.Fatalf("%s/%s: difficulty=%d", topic, tmpl.id, tmpl.difficulty)
			}
			if len(tmpl.values) == 0 {
				t.Fatalf("%s/%s: нет наборов values", topic, tmpl.id)
			}
			for i, set := range tmpl.values {
				rnd := rand.New(rand.NewSource(int64(i + 1)))
				subs, err := resolveValues(set, rnd)
				if err != nil {
					t.Fatalf("%s/%s values[%d]: %v", topic, tmpl.id, i, err)
				}
				rendered, err := renderTemplate(tmpl, subs)
				if err != nil {
					t.Fatalf("%s/%s values[%d]: %v", topic, tmpl.id, i, err)
				}
				if err := validateRenderedTemplate(tmpl.kind, rendered, tmpl.correct, tmpl.formatRE); err != nil {
					t.Fatalf("%s/%s values[%d]: %v", topic, tmpl.id, i, err)
				}
				if _, err := compileChecks(rendered.checks); err != nil {
					t.Fatalf("%s/%s values[%d]: %v", topic, tmpl.id, i, err)
				}
				if rendered.testSrc != "" && !strings.Contains(rendered.testSrc, "func Test") {
					t.Fatalf("%s/%s: тестовый файл без Test-функции", topic, tmpl.id)
				}
			}
		}
	}
}

func TestRenderTaskKeepsSubstitutions(t *testing.T) {
	reg := mustRegistry(t)

	for topic, templates := range reg.byTopic {
		for _, tmpl := range templates {
			rnd := rand.New(rand.NewSource(42))
			task, err := reg.renderTask(tmpl, 42, rnd)
			if err != nil {
				t.Fatalf("%s/%s: %v", topic, tmpl.id, err)
			}
			if tmpl.static == nil && len(task.subs) == 0 {
				t.Fatalf("%s/%s: шаблон с подстановками не сохранил значения", topic, tmpl.id)
			}
			if tmpl.static != nil && len(task.subs) != 0 {
				t.Fatalf("%s/%s: статический шаблон не должен иметь подстановок", topic, tmpl.id)
			}
		}
	}
}

func TestExpandPlaceholders(t *testing.T) {
	subs := map[string]string{"name": "count", "n": "7"}
	got, err := expand("переменная {{ name }} = {{n}}", subs)
	if err != nil {
		t.Fatal(err)
	}
	if got != "переменная count = 7" {
		t.Fatalf("expand = %q", got)
	}
	if _, err := expand("{{missing}}", subs); err == nil {
		t.Fatal("ожидалась ошибка для неизвестной подстановки")
	}
}

func TestTemplateDirectives(t *testing.T) {
	cases := []struct {
		value any
		want  string
	}{
		{map[string]any{"$int": []any{float64(5), float64(5)}}, "5"},
		{map[string]any{"$float": []any{float64(2), float64(2)}}, "2"},
		{map[string]any{"$bool": []any{true}}, "true"},
		{map[string]any{"$pick": []any{"Age"}}, "Age"},
		{map[string]any{"$string": []any{"Go"}}, `"Go"`},
		{map[string]any{"$sliceInt": map[string]any{
			"min": float64(1), "max": float64(1),
			"countMin": float64(2), "countMax": float64(2),
		}}, "[]int{1, 1}"},
	}
	for _, tc := range cases {
		got, err := resolveTemplateValue(tc.value, rand.New(rand.NewSource(1)))
		if err != nil {
			t.Fatalf("%v: %v", tc.value, err)
		}
		if got != tc.want {
			t.Fatalf("%v: got %q, want %q", tc.value, got, tc.want)
		}
	}

	if _, err := resolveTemplateValue(map[string]any{"$nope": 1}, rand.New(rand.NewSource(1))); err == nil {
		t.Fatal("ожидалась ошибка для неизвестной директивы")
	}
}

func TestDirectoryDrivenTopics(t *testing.T) {
	template := `{
		"prompt": "Объяви тип X.",
		"requirements": ["Нужен тип X."],
		"checks": [{"kind": "typeExists", "name": "X"}]
	}`

	fsys := fstest.MapFS{
		"beta/one.json": &fstest.MapFile{Data: []byte(template)},
		"alpha/topic.json": &fstest.MapFile{Data: []byte(
			`{"title": "Альфа", "tag": "a", "description": "Первый раздел", "order": 2}`,
		)},
		"alpha/one.json": &fstest.MapFile{Data: []byte(template)},
	}
	reg, err := LoadRegistry(fsys)
	if err != nil {
		t.Fatal(err)
	}
	topics := reg.Topics()
	if len(topics) != 3 || topics[0].ID != "mixed" || topics[1].ID != "beta" || topics[2].ID != "alpha" {
		t.Fatalf("порядок разделов: %+v", topics)
	}
	if topics[1].Title != "Beta" {
		t.Fatalf("заголовок по умолчанию: %q", topics[1].Title)
	}
	if topics[2].Title != "Альфа" || topics[2].Tag != "a" {
		t.Fatalf("topic.json не применился: %+v", topics[2])
	}

	broken := []fstest.MapFS{
		{"mixed/one.json": &fstest.MapFile{Data: []byte(template)}},
		{"empty/readme.txt": &fstest.MapFile{Data: []byte("no tasks")}},
		{"ok/one.json": &fstest.MapFile{Data: []byte(
			`{"prompt": "{{x}}", "requirements": ["r"], "checks": [{"kind": "typeExists", "name": "X"}], "values": [{}]}`,
		)}},
	}
	for _, fsys := range broken {
		if _, err := LoadRegistry(fsys); err == nil {
			t.Fatalf("ожидалась ошибка для %v", fsys)
		}
	}
}

func TestGenTaskIsDeterministic(t *testing.T) {
	reg := mustRegistry(t)

	first := reg.genTask("conditions", 42)
	if first == nil {
		t.Fatal("genTask вернул nil")
	}
	second := reg.genTask("conditions", 42)
	if first.Prompt != second.Prompt || first.id != second.id || first.Seed != 42 {
		t.Fatalf("один seed дал разные задания: %q / %q", first.Prompt, second.Prompt)
	}
	if first.Topic != "conditions" || first.TopicTitle == "" || first.TopicTag == "" {
		t.Fatalf("не заполнены поля темы: %+v", first)
	}
	if first.Starter == "" {
		t.Fatal("не заполнен starter")
	}
}

func TestBuildSessionUniqueAndBounded(t *testing.T) {
	reg := mustRegistry(t)

	for _, topic := range reg.Topics() {
		size := 5
		if topic.ID == "mixed" {
			size = 12
		}

		tasks, err := reg.BuildSession(topic.ID, size)
		if err != nil {
			t.Fatalf("%s: %v", topic.ID, err)
		}
		if len(tasks) != size {
			t.Fatalf("%s: заданий %d, ожидалось %d", topic.ID, len(tasks), size)
		}

		seen := map[string]bool{}
		for _, task := range tasks {
			if task.Topic != topic.ID && topic.ID != "mixed" {
				t.Fatalf("%s: задание из темы %s", topic.ID, task.Topic)
			}
			if topic.ID == "mixed" && task.Topic == "mixed" {
				t.Fatal("задание не должно иметь тему mixed")
			}
			if seen[task.Prompt] {
				t.Fatalf("%s: повтор задания %q", topic.ID, task.Prompt)
			}
			seen[task.Prompt] = true
		}
	}
}

func TestSessionTaskReproducible(t *testing.T) {
	reg := mustRegistry(t)

	for _, topic := range reg.Topics() {
		tasks, err := reg.BuildSession(topic.ID, 5)
		if err != nil {
			t.Fatalf("%s: %v", topic.ID, err)
		}
		for _, task := range tasks {
			again := reg.genTask(task.Topic, task.Seed)
			if again == nil {
				t.Fatalf("%s: genTask(%s, %d) вернул nil", topic.ID, task.Topic, task.Seed)
			}
			if again.id != task.id || again.Prompt != task.Prompt {
				t.Fatalf("%s: задание не воспроизводится\nбыло: %s / %s\nстало: %s / %s",
					topic.ID, task.id, task.Prompt, again.id, again.Prompt)
			}
			if len(again.checks) != len(task.checks) || again.testSrc != task.testSrc {
				t.Fatalf("%s: проверки или тесты не воспроизводятся", topic.ID)
			}
		}
	}
}

func TestBuildSessionRejectsBadInput(t *testing.T) {
	reg := mustRegistry(t)

	if _, err := reg.BuildSession("nope", 5); err == nil {
		t.Fatal("ожидалась ошибка для неизвестной темы")
	}
	if _, err := reg.BuildSession("vars", 0); err == nil {
		t.Fatal("ожидалась ошибка для нулевого размера")
	}
	if _, err := reg.BuildSession("vars", 31); err == nil {
		t.Fatal("ожидалась ошибка для слишком большого размера")
	}
}

func TestCompileChecksValidation(t *testing.T) {
	bad := []checkSpec{
		{Kind: ""},
		{Kind: "nope"},
		{Kind: "var", Name: "x", Type: "int"},
		{Kind: "shortVar", Name: "x", Value: "not-a-number"},
		{Kind: "node", Function: "F", Nodes: []string{"witch"}, Message: "m"},
		{Kind: "call", Package: "fmt", Message: "m"},
		{Kind: "methodCall", Function: "F", Receiver: "mu", Message: "m"},
	}
	for _, spec := range bad {
		if _, err := compileChecks([]checkSpec{spec}); err == nil {
			t.Fatalf("ожидалась ошибка для %+v", spec)
		}
	}

	good := []checkSpec{
		{Kind: "func", Name: "F", Params: []string{"int"}, Results: []string{"int"}},
		{Kind: "node", Function: "F", Nodes: []string{"if", "for"}, Message: "m"},
		{Kind: "builtin", Function: "append", Message: "m"},
	}
	if _, err := compileChecks(good); err != nil {
		t.Fatalf("корректные проверки не собрались: %v", err)
	}
}

func TestHasTxtarSeparator(t *testing.T) {
	cases := map[string]bool{
		"package main\n":                                    false,
		"// -- not a file --\n":                             false,
		"package main\n-- solution.go --\n":                 true,
		"package main\n-- go.mod --\r\n":                    true,
		"package main\nx := \"-- text --\"\n":               false,
		"package main\n// comment -- still not a file --\n": false,
	}
	for src, want := range cases {
		if got := hasTxtarSeparator(src); got != want {
			t.Fatalf("%q: got %v, want %v", src, got, want)
		}
	}
}

func TestParseBuildErrors(t *testing.T) {
	errors := parseBuildErrors("# command-line-arguments\n./solution.go:7:2: undefined: foo")
	if len(errors) != 1 || !strings.Contains(errors[0], "Строка 7") || !strings.Contains(errors[0], "undefined: foo") {
		t.Fatalf("неожиданный результат: %#v", errors)
	}

	timeout := parseBuildErrors("timeout running go build")
	if len(timeout) != 1 || !strings.Contains(timeout[0], "слишком много времени") {
		t.Fatalf("таймаут не распознан: %#v", timeout)
	}
}

func TestParseTestEvents(t *testing.T) {
	events := []playEvent{
		{Message: "=== RUN   TestTask\n    prog_test.go:9: Grade(100) = \"F\", ожидалось \"A\"\n--- FAIL: TestTask (0.00s)\nFAIL"},
	}
	errors := parseTestEvents(events)
	if len(errors) != 1 || !strings.Contains(errors[0], "Grade(100)") {
		t.Fatalf("неожиданный результат: %#v", errors)
	}
}

func TestResultCacheLRU(t *testing.T) {
	cache := newResultCache(2, time.Minute)
	cache.put("a", CheckResult{OK: true})
	cache.put("b", CheckResult{OK: true})

	if _, ok := cache.get("a"); !ok {
		t.Fatal("a должен быть в кеше")
	}
	cache.put("c", CheckResult{OK: true})

	if _, ok := cache.get("b"); ok {
		t.Fatal("b должен быть вытеснен как самый старый")
	}
	if _, ok := cache.get("a"); !ok {
		t.Fatal("a должен остаться в кеше")
	}
	if _, ok := cache.get("c"); !ok {
		t.Fatal("c должен быть в кеше")
	}
}

func TestResultCacheTTL(t *testing.T) {
	cache := newResultCache(4, time.Nanosecond)
	cache.put("a", CheckResult{OK: true})
	time.Sleep(2 * time.Millisecond)
	if _, ok := cache.get("a"); ok {
		t.Fatal("просроченная запись должна исчезнуть")
	}
}
