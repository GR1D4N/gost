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
	"regexp"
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

	// Типы разделов и заданий. code — обычные задания с кодом (по умолчанию),
	// quiz — вопрос с вариантами ответа, text — свободный ответ.
	taskTypeCode   = "code"
	taskTypeQuiz   = "quiz"
	taskTypeText   = "text"
	topicTypeMixed = "mixed"
)

type checkFn func(*checkCtx) []string

// Topic — раздел тренировки. ID совпадает с именем директории в tasks/.
// Type задаёт формат заданий раздела: code, quiz или text.
type Topic struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Tag         string `json:"tag"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

// topicMeta — необязательный topic.json внутри директории раздела.
type topicMeta struct {
	Title       string `json:"title,omitempty"`
	Tag         string `json:"tag,omitempty"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type,omitempty"`
	Order       int    `json:"order,omitempty"`
}

// Task — готовое задание. Поля с маленькой буквы не уходят в JSON:
// тесты и проверки остаются на сервере.
type Task struct {
	Topic        string   `json:"topic"`
	TopicTitle   string   `json:"topicTitle"`
	TopicTag     string   `json:"topicTag"`
	Seed         int64    `json:"seed"`
	Type         string   `json:"type"`
	Prompt       string   `json:"prompt"`
	Requirements []string `json:"requirements"`
	Starter      string   `json:"starter"`
	Options      []string `json:"options,omitempty"`
	Snippet      string   `json:"snippet,omitempty"`
	Placeholder  string   `json:"placeholder,omitempty"`
	Multiple     bool     `json:"multiple,omitempty"`
	Difficulty   int      `json:"difficulty"`
	Ticket       string   `json:"ticket,omitempty"` // подписан сервером при выдаче задания

	id            string
	testSrc       string
	skipCompile   bool
	checks        []checkFn
	subs          map[string]string
	correct       []int
	answers       []string
	explanation   string
	formatRE      *regexp.Regexp
	formatMessage string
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

// templateSpec — формат файла шаблона задания. Набор полей зависит от типа
// раздела: code использует checks/testFile, quiz — options/correct, text —
// snippet/answers/format.
type templateSpec struct {
	Difficulty   int              `json:"difficulty,omitempty"`
	Prompt       string           `json:"prompt"`
	Requirements []string         `json:"requirements,omitempty"`
	Starter      string           `json:"starter,omitempty"`
	TestFile     string           `json:"testFile,omitempty"`
	SkipCompile  bool             `json:"skipCompile,omitempty"`
	Checks       []checkSpec      `json:"checks"`
	Values       []map[string]any `json:"values,omitempty"`

	Options     []string `json:"options,omitempty"`
	Correct     []int    `json:"correct,omitempty"`
	Snippet     string   `json:"snippet,omitempty"`
	Answers     []string `json:"answers,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Explanation string   `json:"explanation,omitempty"`
	Format      string   `json:"format,omitempty"`
	FormatError string   `json:"formatError,omitempty"`
}

// taskTemplate — шаблон, загруженный и проверенный на всех наборах values.
type taskTemplate struct {
	id            string
	topic         string
	kind          string
	difficulty    int
	prompt        string
	requirements  []string
	starter       string
	skipCompile   bool
	checks        []checkSpec
	testRaw       string
	values        []map[string]any
	options       []string
	correct       []int
	snippet       string
	answers       []string
	placeholder   string
	explanation   string
	formatRE      *regexp.Regexp
	formatMessage string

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
			Type:        taskTypeCode,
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
			if strings.TrimSpace(tm.Type) != "" {
				kind, err := parseTaskType(tm.Type)
				if err != nil {
					return nil, fmt.Errorf("%s/topic.json: %w", id, err)
				}
				meta.Type = kind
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
		Type:        topicTypeMixed,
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
			tmpl, err := reg.compileTemplate(fsys, sec.id, sec.meta.Type, id, spec)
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

// normalizeTextAnswer приводит свободный ответ к каноническому виду:
// регистр и пробелы не важны, обрамляющие кавычки/бэктики отбрасываются.
func normalizeTextAnswer(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.Trim(s, "`\"'")
	return strings.Join(strings.Fields(s), "")
}

// formatTextAnswerCandidate убирает пробелы по краям и обрамляющие
// кавычки/бэктики, чтобы ответ в бэктиках проходил проверку формата.
func formatTextAnswerCandidate(s string) string {
	s = strings.TrimSpace(s)
	return strings.TrimSpace(strings.Trim(s, "`\"'"))
}

func parseTaskType(raw string) (string, error) {
	kind := strings.ToLower(strings.TrimSpace(raw))
	switch kind {
	case taskTypeCode, taskTypeQuiz, taskTypeText:
		return kind, nil
	default:
		return "", fmt.Errorf("неизвестный тип раздела %q (допустимы code, quiz, text)", raw)
	}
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

func (r *Registry) compileTemplate(fsys fs.FS, topic, kind, id string, spec templateSpec) (*taskTemplate, error) {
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
	if err := validateTemplateFields(kind, spec); err != nil {
		return nil, err
	}
	if kind == taskTypeCode && len(spec.Checks) == 0 {
		return nil, errors.New("нет ни одной проверки")
	}

	var formatRE *regexp.Regexp
	formatMessage := strings.TrimSpace(spec.FormatError)
	if kind == taskTypeText && formatMessage == "" {
		formatMessage = "Ответ не соответствует требуемому формату."
	}
	if kind == taskTypeText && (strings.Contains(spec.Format, "{{") || strings.Contains(spec.FormatError, "{{")) {
		return nil, errors.New("format и formatError не поддерживают подстановки")
	}
	if kind == taskTypeText && strings.TrimSpace(spec.Format) != "" {
		re, err := regexp.Compile(spec.Format)
		if err != nil {
			return nil, fmt.Errorf("некорректное регулярное выражение format: %w", err)
		}
		formatRE = re
	}

	var testRaw string
	if kind == taskTypeCode && strings.TrimSpace(spec.TestFile) != "" {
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
		id:            id,
		topic:         topic,
		kind:          kind,
		difficulty:    difficulty,
		prompt:        spec.Prompt,
		requirements:  spec.Requirements,
		starter:       spec.Starter,
		skipCompile:   spec.SkipCompile,
		checks:        spec.Checks,
		testRaw:       testRaw,
		values:        values,
		options:       spec.Options,
		correct:       spec.Correct,
		snippet:       spec.Snippet,
		answers:       spec.Answers,
		placeholder:   spec.Placeholder,
		explanation:   spec.Explanation,
		formatRE:      formatRE,
		formatMessage: formatMessage,
	}
	if kind == taskTypeCode && tmpl.starter == "" {
		tmpl.starter = defaultStarter
	}

	keys := collectPlaceholders(spec, testRaw)
	if len(keys) == 0 {
		rendered, err := renderTemplate(tmpl, map[string]string{})
		if err != nil {
			return nil, err
		}
		if err := validateRenderedTemplate(kind, rendered, spec.Correct, formatRE); err != nil {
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
		if err := validateRenderedTemplate(kind, rendered, spec.Correct, formatRE); err != nil {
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

// validateTemplateFields не даёт смешивать форматы заданий и молча
// игнорировать опечатки в полях другого типа.
func validateTemplateFields(kind string, spec templateSpec) error {
	hasTextOnly := spec.Snippet != "" || len(spec.Answers) > 0 || spec.Placeholder != "" ||
		spec.Format != "" || spec.FormatError != ""
	hasQuizOnly := len(spec.Options) > 0 || len(spec.Correct) > 0
	hasCodeOnly := len(spec.Checks) > 0 || spec.TestFile != "" || spec.SkipCompile || spec.Starter != ""

	switch kind {
	case taskTypeCode:
		if hasQuizOnly || hasTextOnly || spec.Explanation != "" {
			return errors.New("поля quiz/text недопустимы для раздела code")
		}
	case taskTypeQuiz:
		if hasCodeOnly || hasTextOnly {
			return errors.New("для раздела quiz допустимы только options/correct/explanation/requirements и values")
		}
		if len(spec.Options) < 2 {
			return errors.New("quiz: нужно минимум два варианта options")
		}
		if len(spec.Correct) == 0 {
			return errors.New("quiz: не заданы правильные ответы correct")
		}
	case taskTypeText:
		if hasCodeOnly || hasQuizOnly {
			return errors.New("для раздела text допустимы только snippet/answers/format/explanation/requirements и values")
		}
		if len(spec.Answers) == 0 {
			return errors.New("text: не заданы допустимые ответы answers")
		}
	default:
		return fmt.Errorf("неизвестный тип раздела %q", kind)
	}
	return nil
}

func validateRenderedTemplate(kind string, rendered *renderedTemplate, correct []int, formatRE *regexp.Regexp) error {
	switch kind {
	case taskTypeQuiz:
		if len(rendered.options) < 2 {
			return errors.New("quiz: нужно минимум два варианта options")
		}
		seen := map[string]bool{}
		for i, option := range rendered.options {
			text := strings.TrimSpace(option)
			if text == "" {
				return fmt.Errorf("quiz: пустой вариант options[%d]", i)
			}
			if seen[text] {
				return fmt.Errorf("quiz: повторяющийся вариант %q", text)
			}
			seen[text] = true
		}
		if len(correct) == 0 {
			return errors.New("quiz: не заданы правильные ответы correct")
		}
		seenIdx := map[int]bool{}
		for _, idx := range correct {
			if idx < 0 || idx >= len(rendered.options) {
				return fmt.Errorf("quiz: correct[%d] вне диапазона options", idx)
			}
			if seenIdx[idx] {
				return fmt.Errorf("quiz: correct содержит повтор %d", idx)
			}
			seenIdx[idx] = true
		}
	case taskTypeText:
		if len(rendered.answers) == 0 {
			return errors.New("text: не заданы допустимые ответы answers")
		}
		seen := map[string]bool{}
		for i, answer := range rendered.answers {
			key := normalizeTextAnswer(answer)
			if key == "" {
				return fmt.Errorf("text: пустой ответ answers[%d]", i)
			}
			if seen[key] {
				return fmt.Errorf("text: повторяющийся ответ %q", answer)
			}
			if formatRE != nil && !formatRE.MatchString(formatTextAnswerCandidate(answer)) {
				return fmt.Errorf("text: ответ %q не соответствует формату format", answer)
			}
			seen[key] = true
		}
	}
	return nil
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
	options, err := expandStringSlice(tmpl.options, subs)
	if err != nil {
		return nil, err
	}
	answers, err := expandStringSlice(tmpl.answers, subs)
	if err != nil {
		return nil, err
	}
	snippet, err := expand(tmpl.snippet, subs)
	if err != nil {
		return nil, err
	}
	placeholder, err := expand(tmpl.placeholder, subs)
	if err != nil {
		return nil, err
	}
	explanation, err := expand(tmpl.explanation, subs)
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
		options:      options,
		answers:      answers,
		snippet:      snippet,
		placeholder:  placeholder,
		explanation:  explanation,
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

// taskKind возвращает тип задания, которое будет выбрано для темы и seed.
// Нужен API, чтобы не занимать слот компилятора локальными проверками.
func (r *Registry) taskKind(topic string, seed int64) string {
	templates := r.byTopic[topic]
	if len(templates) == 0 {
		return ""
	}
	rnd := rand.New(rand.NewSource(seed))
	return templates[rnd.Intn(len(templates))].kind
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
		Topic:         meta.ID,
		TopicTitle:    meta.Title,
		TopicTag:      meta.Tag,
		Seed:          seed,
		Type:          tmpl.kind,
		Prompt:        tmpl.prompt,
		Requirements:  tmpl.requirements,
		Starter:       tmpl.starter,
		Options:       append([]string(nil), tmpl.options...),
		Snippet:       tmpl.snippet,
		Placeholder:   tmpl.placeholder,
		Multiple:      len(tmpl.correct) > 1,
		Difficulty:    tmpl.difficulty,
		id:            tmpl.topic + "/" + tmpl.id,
		skipCompile:   tmpl.skipCompile,
		correct:       append([]int(nil), tmpl.correct...),
		answers:       append([]string(nil), tmpl.answers...),
		explanation:   tmpl.explanation,
		formatRE:      tmpl.formatRE,
		formatMessage: tmpl.formatMessage,
	}
	if task.Type == "" {
		task.Type = taskTypeCode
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
	task.Options = rendered.options
	task.Snippet = rendered.snippet
	task.Placeholder = rendered.placeholder
	task.answers = rendered.answers
	task.explanation = rendered.explanation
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
