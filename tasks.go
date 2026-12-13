package main

import (
	"bytes"
	crand "crypto/rand"
	"embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"log/slog"
	"math/rand"
	"path"
	"sort"
	"strings"
	"time"
)

// Задания лежат в tasks/<раздел>/<шаблон>.json. Раздел — это просто
// директория: чтобы добавить новый, достаточно создать папку с заданиями и
// необязательным topic.json. Всё встраивается в бинарник и читается один раз
// на старте.
//
//go:embed tasks
var tasksFS embed.FS

const (
	defaultStarter = "package main\n\n"
	// mixedTopicID — виртуальный режим смешанной тренировки. Отдельной
	// директории для него нет: задания каждый раз берутся из случайных
	// разделов во время сборки сессии.
	mixedTopicID = "mixed"
)

type checkFn func(*checkCtx) []string

// Topic — раздел тренировки. ID совпадает с именем директории в tasks/.
type Topic struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Tag         string `json:"tag"`
	Description string `json:"description"`
}

// topicMeta — необязательный topic.json внутри директории раздела.
type topicMeta struct {
	Title       string `json:"title,omitempty"`
	Tag         string `json:"tag,omitempty"`
	Description string `json:"description,omitempty"`
	Order       int    `json:"order,omitempty"`
}

// Task — готовое задание. Поля с маленькой буквы не уходят в JSON:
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
	Ticket       string   `json:"ticket,omitempty"` // подписан сервером при выдаче задания

	id          string
	testSrc     string
	skipCompile bool
	checks      []checkFn
	subs        map[string]string
}

// checkSpec — декларативное описание одной проверки в JSON.
type checkSpec struct {
	Kind     string            `json:"kind"`
	Name     string            `json:"name,omitempty"`
	Type     string            `json:"type,omitempty"`
	Value    string            `json:"value,omitempty"`
	Params   []string          `json:"params,omitempty"`
	Results  []string          `json:"results,omitempty"`
	Pointer  *bool             `json:"pointer,omitempty"`
	Fields   map[string]string `json:"fields,omitempty"`
	Embedded string            `json:"embedded,omitempty"`
	Methods  map[string]string `json:"methods,omitempty"`
	Receiver string            `json:"receiver,omitempty"`
	Method   string            `json:"method,omitempty"`
	Function string            `json:"function,omitempty"`
	Nodes    []string          `json:"nodes,omitempty"`
	Package  string            `json:"package,omitempty"`
	Call     string            `json:"call,omitempty"`
	Message  string            `json:"message,omitempty"`
}

// templateSpec — формат файла шаблона задания.
type templateSpec struct {
	Difficulty   int              `json:"difficulty,omitempty"`
	Prompt       string           `json:"prompt"`
	Requirements []string         `json:"requirements,omitempty"`
	Starter      string           `json:"starter,omitempty"`
	TestFile     string           `json:"testFile,omitempty"`
	SkipCompile  bool             `json:"skipCompile,omitempty"`
	Checks       []checkSpec      `json:"checks"`
	Values       []map[string]any `json:"values,omitempty"`
}

// taskTemplate — шаблон, загруженный и проверенный на всех наборах values.
type taskTemplate struct {
	id           string
	topic        string
	difficulty   int
	prompt       string
	requirements []string
	starter      string
	skipCompile  bool
	checks       []checkSpec
	testRaw      string
	values       []map[string]any

	// static заполнен, если в шаблоне нет подстановок: тогда результат
	// можно собрать один раз на старте.
	static *staticTask
}

type staticTask struct {
	checks  []checkFn
	testSrc string
}

type Registry struct {
	topics     []Topic
	topicIndex map[string]Topic
	byTopic    map[string][]*taskTemplate
}

// LoadRegistry обходит директории разделов в fs. Порядок разделов задаётся
// полем order в topic.json, затем алфавитом. Пустые разделы запрещены.
func LoadRegistry(fsys fs.FS) (*Registry, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать каталог заданий: %w", err)
	}

	type section struct {
		id    string
		meta  Topic
		order int
	}
	var sections []section
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		id := entry.Name()
		if id == mixedTopicID {
			return nil, fmt.Errorf("имя директории %q зарезервировано за смешанной тренировкой", mixedTopicID)
		}
		title := titleFromID(id)
		meta := Topic{
			ID:          id,
			Title:       title,
			Tag:         id,
			Description: "Задания раздела «" + title + "».",
		}
		order := 0

		data, err := fs.ReadFile(fsys, path.Join(id, "topic.json"))
		switch {
		case err == nil:
			var tm topicMeta
			if err := decodeStrict(data, &tm); err != nil {
				return nil, fmt.Errorf("%s/topic.json: %w", id, err)
			}
			if strings.TrimSpace(tm.Title) != "" {
				meta.Title = strings.TrimSpace(tm.Title)
			}
			if strings.TrimSpace(tm.Tag) != "" {
				meta.Tag = strings.TrimSpace(tm.Tag)
			}
			if strings.TrimSpace(tm.Description) != "" {
				meta.Description = strings.TrimSpace(tm.Description)
			}
			order = tm.Order
		case !errors.Is(err, fs.ErrNotExist):
			return nil, fmt.Errorf("%s/topic.json: %w", id, err)
		}
		sections = append(sections, section{id: id, meta: meta, order: order})
	}
	if len(sections) == 0 {
		return nil, errors.New("в каталоге tasks нет ни одного раздела")
	}
	sort.Slice(sections, func(i, j int) bool {
		if sections[i].order != sections[j].order {
			return sections[i].order < sections[j].order
		}
		return sections[i].id < sections[j].id
	})

	reg := &Registry{
		topics:     make([]Topic, 0, len(sections)+1),
		topicIndex: make(map[string]Topic, len(sections)+1),
		byTopic:    make(map[string][]*taskTemplate, len(sections)),
	}
	mixed := Topic{
		ID:          mixedTopicID,
		Title:       "Общая тренировка",
		Tag:         "mix",
		Description: "Задания из всех разделов вперемешку — проверка на прочность.",
	}
	reg.topics = append(reg.topics, mixed)
	reg.topicIndex[mixed.ID] = mixed

	for _, sec := range sections {
		reg.topics = append(reg.topics, sec.meta)
		reg.topicIndex[sec.meta.ID] = sec.meta
	}

	for _, sec := range sections {
		files, err := fs.ReadDir(fsys, sec.id)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", sec.id, err)
		}
		var templates []*taskTemplate
		for _, entry := range files {
			name := entry.Name()
			if entry.IsDir() || strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".json") || name == "topic.json" {
				continue
			}
			id := strings.TrimSuffix(name, ".json")
			data, err := fs.ReadFile(fsys, path.Join(sec.id, name))
			if err != nil {
				return nil, fmt.Errorf("%s/%s: %w", sec.id, name, err)
			}
			var spec templateSpec
			if err := decodeStrict(data, &spec); err != nil {
				return nil, fmt.Errorf("%s/%s: %w", sec.id, name, err)
			}
			tmpl, err := reg.compileTemplate(fsys, sec.id, id, spec)
			if err != nil {
				return nil, fmt.Errorf("%s/%s: %w", sec.id, name, err)
			}
			templates = append(templates, tmpl)
		}
		if len(templates) == 0 {
			return nil, fmt.Errorf("раздел %q пуст: добавь хотя бы один JSON-шаблон", sec.id)
		}
		sort.Slice(templates, func(i, j int) bool { return templates[i].id < templates[j].id })
		reg.byTopic[sec.id] = templates
	}
	return reg, nil
}

func titleFromID(id string) string {
	s := strings.ReplaceAll(strings.ReplaceAll(id, "-", " "), "_", " ")
	if s == "" {
		return id
	}
	r := []rune(s)
	if r[0] >= 'a' && r[0] <= 'z' {
		r[0] -= 'a' - 'A'
	}
	return string(r)
}

func decodeStrict(data []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("лишние данные после JSON-объекта")
	}
	return nil
}

func (r *Registry) compileTemplate(fsys fs.FS, topic, id string, spec templateSpec) (*taskTemplate, error) {
	if strings.TrimSpace(spec.Prompt) == "" {
		return nil, errors.New("пустой prompt")
	}
	difficulty := spec.Difficulty
	if difficulty == 0 {
		difficulty = 2
	}
	if difficulty < 1 || difficulty > 5 {
		return nil, errors.New("difficulty должна быть от 1 до 5")
	}
	if len(spec.Checks) == 0 {
		return nil, errors.New("нет ни одной проверки")
	}

	var testRaw string
	if strings.TrimSpace(spec.TestFile) != "" {
		if !fs.ValidPath(spec.TestFile) || strings.Contains(spec.TestFile, "..") {
			return nil, fmt.Errorf("некорректное имя файла тестов %q", spec.TestFile)
		}
		data, err := fs.ReadFile(fsys, path.Join(topic, spec.TestFile))
		if err != nil {
			return nil, fmt.Errorf("не удалось прочитать тесты %s: %w", spec.TestFile, err)
		}
		testRaw = string(data)
	}

	values := spec.Values
	if len(values) == 0 {
		values = []map[string]any{{}}
	}
	tmpl := &taskTemplate{
		id:           id,
		topic:        topic,
		difficulty:   difficulty,
		prompt:       spec.Prompt,
		requirements: spec.Requirements,
		starter:      spec.Starter,
		skipCompile:  spec.SkipCompile,
		checks:       spec.Checks,
		testRaw:      testRaw,
		values:       values,
	}
	if tmpl.starter == "" {
		tmpl.starter = defaultStarter
	}

	keys := collectPlaceholders(spec, testRaw)
	if len(keys) == 0 {
		rendered, err := renderTemplate(tmpl, map[string]string{})
		if err != nil {
			return nil, err
		}
		checks, err := compileChecks(rendered.checks)
		if err != nil {
			return nil, err
		}
		if err := validateTestSource(id, rendered.testSrc); err != nil {
			return nil, err
		}
		tmpl.static = &staticTask{checks: checks, testSrc: rendered.testSrc}
		return tmpl, nil
	}

	for i, set := range values {
		for _, key := range keys {
			if _, ok := set[key]; !ok {
				return nil, fmt.Errorf("values[%d]: нет значения для {{%s}}", i, key)
			}
		}
		// Проверяем шаблон на детерминированном наборе: min/max директив
		// достаточно, чтобы поймать ошибки в JSON, типах и тестах.
		rnd := rand.New(rand.NewSource(int64(i + 1)))
		subs, err := resolveValues(set, rnd)
		if err != nil {
			return nil, fmt.Errorf("values[%d]: %w", i, err)
		}
		rendered, err := renderTemplate(tmpl, subs)
		if err != nil {
			return nil, fmt.Errorf("values[%d]: %w", i, err)
		}
		if _, err := compileChecks(rendered.checks); err != nil {
			return nil, fmt.Errorf("values[%d]: %w", i, err)
		}
		if err := validateTestSource(id, rendered.testSrc); err != nil {
			return nil, fmt.Errorf("values[%d]: %w", i, err)
		}
	}
	return tmpl, nil
}

func renderTemplate(tmpl *taskTemplate, subs map[string]string) (*renderedTemplate, error) {
	prompt, err := expand(tmpl.prompt, subs)
	if err != nil {
		return nil, err
	}
	requirements, err := expandStringSlice(tmpl.requirements, subs)
	if err != nil {
		return nil, err
	}
	starter, err := expand(tmpl.starter, subs)
	if err != nil {
		return nil, err
	}
	testSrc, err := expand(tmpl.testRaw, subs)
	if err != nil {
		return nil, err
	}
	checks := make([]checkSpec, 0, len(tmpl.checks))
	for _, spec := range tmpl.checks {
		rendered, err := renderCheck(spec, subs)
		if err != nil {
			return nil, err
		}
		checks = append(checks, rendered)
	}
	return &renderedTemplate{
		prompt:       prompt,
		requirements: requirements,
		starter:      starter,
		checks:       checks,
		testSrc:      testSrc,
	}, nil
}

func validateTestSource(id, src string) error {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	file, err := parser.ParseFile(token.NewFileSet(), id+"_test.go", src, parser.AllErrors)
	if err != nil {
		return fmt.Errorf("тесты: %w", err)
	}
	if file.Name.Name != "main" {
		return errors.New("тесты: пакет должен называться main")
	}
	return nil
}

// Topics возвращает разделы в порядке из topic.json / имён директорий.
func (r *Registry) Topics() []Topic {
	return r.topics
}

func (r *Registry) ValidTopic(id string) bool {
	_, ok := r.topicIndex[id]
	return ok
}

// taskCount возвращает число шаблонов (без учёта наборов значений).
func (r *Registry) taskCount() int {
	n := 0
	for _, templates := range r.byTopic {
		n += len(templates)
	}
	return n
}

func (r *Registry) topicByID(id string) Topic {
	if t, ok := r.topicIndex[id]; ok {
		return t
	}
	return Topic{ID: id, Title: id, Tag: id}
}

// genTask детерминированно строит задание по теме и seed: выбирает шаблон,
// набор values и рандомизирует директивы тем же seed.
func (r *Registry) genTask(topic string, seed int64) *Task {
	templates := r.byTopic[topic]
	if len(templates) == 0 {
		return nil
	}
	rnd := rand.New(rand.NewSource(seed))
	tmpl := templates[rnd.Intn(len(templates))]
	task, err := r.renderTask(tmpl, seed, rnd)
	if err != nil {
		slog.Error("task render failed", "topic", topic, "template", tmpl.id, "err", err)
		return nil
	}
	return task
}

// renderTask заполняет один шаблон значениями, выбранными по seed.
// Отдельный метод нужен тестам и отладке: genTask сначала выбирает шаблон.
func (r *Registry) renderTask(tmpl *taskTemplate, seed int64, rnd *rand.Rand) (*Task, error) {
	meta := r.topicByID(tmpl.topic)

	task := &Task{
		Topic:        meta.ID,
		TopicTitle:   meta.Title,
		TopicTag:     meta.Tag,
		Seed:         seed,
		Prompt:       tmpl.prompt,
		Requirements: tmpl.requirements,
		Starter:      tmpl.starter,
		Difficulty:   tmpl.difficulty,
		id:           tmpl.topic + "/" + tmpl.id,
		skipCompile:  tmpl.skipCompile,
	}

	if tmpl.static != nil {
		task.checks = tmpl.static.checks
		task.testSrc = tmpl.static.testSrc
		return task, nil
	}

	set := tmpl.values[rnd.Intn(len(tmpl.values))]
	subs, err := resolveValues(set, rnd)
	if err != nil {
		return nil, err
	}
	rendered, err := renderTemplate(tmpl, subs)
	if err != nil {
		return nil, err
	}
	checks, err := compileChecks(rendered.checks)
	if err != nil {
		return nil, err
	}
	task.Prompt = rendered.prompt
	task.Requirements = rendered.requirements
	task.Starter = rendered.starter
	task.checks = checks
	task.testSrc = rendered.testSrc
	task.subs = subs
	return task, nil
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
func (r *Registry) BuildSession(topic string, size int) ([]*Task, error) {
	if !r.ValidTopic(topic) {
		return nil, errors.New("неизвестная тема тренировки")
	}
	if size < 1 || size > 30 {
		return nil, errors.New("некорректное количество заданий")
	}

	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// В смешанном режиме просто берём случайный раздел для каждого задания.
	var order []string
	if topic == mixedTopicID {
		pool := make([]string, 0, len(r.topics))
		for _, t := range r.topics {
			if t.ID != mixedTopicID {
				pool = append(pool, t.ID)
			}
		}
		for i := 0; i < size; i++ {
			order = append(order, pool[rnd.Intn(len(pool))])
		}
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
			candidate := r.genTask(tp, randomSeed())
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

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
