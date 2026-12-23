package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestEmbeddedComplexityTopic(t *testing.T) {
	reg := mustRegistry(t)

	topic, ok := reg.topicIndex["complexity"]
	if !ok {
		t.Fatal("раздел complexity должен быть встроен")
	}
	if topic.Type != taskTypeText {
		t.Fatalf("тип раздела complexity: %q, ожидался text", topic.Type)
	}
	for _, tp := range reg.Topics() {
		switch tp.ID {
		case mixedTopicID:
			if tp.Type != topicTypeMixed {
				t.Fatalf("тип mixed: %q, ожидался %q", tp.Type, topicTypeMixed)
			}
		case "complexity":
		default:
			if tp.Type != taskTypeCode {
				t.Fatalf("тип существующего раздела %s: %q, ожидался code", tp.ID, tp.Type)
			}
		}
	}
	templates := reg.byTopic["complexity"]
	if len(templates) < 20 || len(templates) > 30 {
		t.Fatalf("заданий сложности: %d, ожидалось от 20 до 30", len(templates))
	}
	seen := map[string]bool{}
	seenSnippets := map[string]bool{}
	memoryTasks := 0
	for _, tmpl := range templates {
		if tmpl.kind != taskTypeText {
			t.Fatalf("%s: тип %q, ожидался text", tmpl.id, tmpl.kind)
		}
		if strings.TrimSpace(tmpl.snippet) == "" {
			t.Fatalf("%s: нет примера кода", tmpl.id)
		}
		if seen[tmpl.prompt] {
			t.Fatalf("повторяющееся условие задания: %q", tmpl.prompt)
		}
		seen[tmpl.prompt] = true
		if seenSnippets[tmpl.snippet] {
			t.Fatalf("повторяющийся пример кода в %s", tmpl.id)
		}
		seenSnippets[tmpl.snippet] = true
		if strings.Contains(strings.ToLower(tmpl.prompt), "память") {
			memoryTasks++
		}
	}
	if memoryTasks < 4 {
		t.Fatalf("заданий с оценкой дополнительной памяти: %d, ожидалось не меньше 4", memoryTasks)
	}

	// Ответы и объяснения не должны утекать клиенту в JSON задания.
	task := reg.genTask("complexity", 1)
	raw, err := json.Marshal(task)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"answers", "correct", "explanation"} {
		if _, leaked := wire[secret]; leaked {
			t.Fatalf("поле %q не должно попадать в JSON задания", secret)
		}
	}
	if wire["type"] != taskTypeText || wire["ticket"] != nil {
		t.Fatalf("неожиданный JSON задания: %s", raw)
	}
}

func TestTopicAndTaskTypeValidation(t *testing.T) {
	codeTask := `{"prompt": "p", "checks": [{"kind": "typeExists", "name": "X"}]}`
	quizTask := `{"prompt": "p", "options": ["a", "b"], "correct": [1]}`
	textTask := `{"prompt": "p", "answers": ["O(n)"], "format": "^[Oo]\\(.+\\)$"}`

	if _, err := LoadRegistry(fstest.MapFS{
		"ok/topic.json": &fstest.MapFile{Data: []byte(`{"type": "quiz"}`)},
		"ok/one.json":   &fstest.MapFile{Data: []byte(quizTask)},
	}); err != nil {
		t.Fatalf("валидный quiz-раздел не загрузился: %v", err)
	}
	if _, err := LoadRegistry(fstest.MapFS{
		"ok/topic.json": &fstest.MapFile{Data: []byte(`{"type": "text"}`)},
		"ok/one.json":   &fstest.MapFile{Data: []byte(textTask)},
	}); err != nil {
		t.Fatalf("валидный text-раздел не загрузился: %v", err)
	}

	broken := []fstest.MapFS{
		{"bad/topic.json": &fstest.MapFile{Data: []byte(`{"type": "nope"}`)}, "bad/one.json": &fstest.MapFile{Data: []byte(codeTask)}},
		{"bad/topic.json": &fstest.MapFile{Data: []byte(`{"type": "quiz"}`)}, "bad/one.json": &fstest.MapFile{Data: []byte(`{"prompt": "p", "correct": [0]}`)}},
		{"bad/topic.json": &fstest.MapFile{Data: []byte(`{"type": "quiz"}`)}, "bad/one.json": &fstest.MapFile{Data: []byte(`{"prompt": "p", "options": ["a", "b"], "correct": [2]}`)}},
		{"bad/topic.json": &fstest.MapFile{Data: []byte(`{"type": "quiz"}`)}, "bad/one.json": &fstest.MapFile{Data: []byte(`{"prompt": "p", "options": ["a", "b"], "correct": [0, 0]}`)}},
		{"bad/topic.json": &fstest.MapFile{Data: []byte(`{"type": "quiz"}`)}, "bad/one.json": &fstest.MapFile{Data: []byte(`{"prompt": "p", "options": ["a", "b"], "correct": [0], "answers": ["x"]}`)}},
		{"bad/topic.json": &fstest.MapFile{Data: []byte(`{"type": "text"}`)}, "bad/one.json": &fstest.MapFile{Data: []byte(`{"prompt": "p"}`)}},
		{"bad/topic.json": &fstest.MapFile{Data: []byte(`{"type": "text"}`)}, "bad/one.json": &fstest.MapFile{Data: []byte(`{"prompt": "p", "answers": ["O(n)", " o(n) "]}`)}},
		{"bad/topic.json": &fstest.MapFile{Data: []byte(`{"type": "text"}`)}, "bad/one.json": &fstest.MapFile{Data: []byte(`{"prompt": "p", "answers": ["x"], "format": "("}`)}},
		{"bad/topic.json": &fstest.MapFile{Data: []byte(`{"type": "text"}`)}, "bad/one.json": &fstest.MapFile{Data: []byte(`{"prompt": "p", "answers": ["n"], "format": "^[Oo]\\(.+\\)$"}`)}},
		{"bad/topic.json": &fstest.MapFile{Data: []byte(`{"type": "text"}`)}, "bad/one.json": &fstest.MapFile{Data: []byte(`{"prompt": "p", "answers": ["x"], "options": ["a", "b"]}`)}},
		{"bad/one.json": &fstest.MapFile{Data: []byte(`{"prompt": "p", "checks": [{"kind": "typeExists", "name": "X"}], "answers": ["x"]}`)}},
	}
	for i, fsys := range broken {
		if _, err := LoadRegistry(fsys); err == nil {
			t.Fatalf("случай %d: ожидалась ошибка загрузки", i)
		}
	}
}

func TestQuizAndTextTemplatesExpand(t *testing.T) {
	fsys := fstest.MapFS{
		"quiz/topic.json": &fstest.MapFile{Data: []byte(`{"type": "quiz"}`)},
		"quiz/one.json": &fstest.MapFile{Data: []byte(`{
			"prompt": "Выбери {{pick}}.",
			"options": ["{{pick}}", "другой"],
			"correct": [0],
			"explanation": "Верный вариант: {{pick}}.",
			"values": [{"pick": "первый"}]
		}`)},
		"text/topic.json": &fstest.MapFile{Data: []byte(`{"type": "text"}`)},
		"text/one.json": &fstest.MapFile{Data: []byte(`{
			"prompt": "Оцени сложность обхода {{n}} элементов.",
			"snippet": "for i := 0; i < {{n}}; i++ {}",
			"answers": ["O({{n}})"],
			"format": "^[Oo]\\(.+\\)$",
			"explanation": "Ровно {{n}} итераций.",
			"values": [{"n": "n"}]
		}`)},
	}
	reg, err := LoadRegistry(fsys)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ topic, typ, prompt string }{
		{"quiz", taskTypeQuiz, "Выбери первый."},
		{"text", taskTypeText, "Оцени сложность обхода n элементов."},
	} {
		if got := reg.taskKind(tc.topic, 7); got != tc.typ {
			t.Fatalf("%s: taskKind=%q, ожидался %q", tc.topic, got, tc.typ)
		}
		task := reg.genTask(tc.topic, 7)
		if task == nil || task.Type != tc.typ || task.Prompt != tc.prompt {
			t.Fatalf("%s: задание не раскрылось: %+v", tc.topic, task)
		}
		if tc.typ == taskTypeQuiz {
			if len(task.Options) != 2 || task.Options[0] != "первый" || task.explanation != "Верный вариант: первый." {
				t.Fatalf("quiz не раскрыл поля: %+v", task)
			}
		} else {
			if !strings.Contains(task.Snippet, "< n;") || len(task.answers) != 1 || task.answers[0] != "O(n)" || task.explanation != "Ровно n итераций." {
				t.Fatalf("text не раскрыл поля: %+v", task)
			}
		}
	}
}

func TestCheckQuizAndTextAnswers(t *testing.T) {
	fsys := fstest.MapFS{
		"quiz/topic.json": &fstest.MapFile{Data: []byte(`{"title": "Quiz", "type": "quiz"}`)},
		"quiz/one.json": &fstest.MapFile{Data: []byte(`{
			"prompt": "Выбери второй вариант.",
			"requirements": ["Один вариант."],
			"options": ["первый", "второй", "третий"],
			"correct": [1],
			"explanation": "Верный вариант — второй."
		}`)},
		"multi/topic.json": &fstest.MapFile{Data: []byte(`{"type": "quiz"}`)},
		"multi/one.json": &fstest.MapFile{Data: []byte(`{
			"prompt": "Выбери несколько.",
			"options": ["a", "b", "c"],
			"correct": [0, 2],
			"explanation": "Нужны a и c."
		}`)},
		"text/topic.json": &fstest.MapFile{Data: []byte(`{"type": "text"}`)},
		"text/one.json": &fstest.MapFile{Data: []byte(`{
			"prompt": "Сложность?",
			"requirements": ["Формат O(...)."],
			"snippet": "func F(a []int) { for range a {} }",
			"answers": ["O(n)"],
			"format": "^[Oo]\\(.+\\)$",
			"formatError": "Нужен формат O(...).",
			"explanation": "Один проход по срезу."
		}`)},
	}
	reg, err := LoadRegistry(fsys)
	if err != nil {
		t.Fatal(err)
	}
	exec := &fakeExecutor{resp: &playResponse{Status: 0}}
	checker := newCheckerWithExecutor(reg, exec)
	ctx := context.Background()

	quiz := reg.genTask("quiz", 1)
	if quiz.Type != taskTypeQuiz || quiz.Multiple {
		t.Fatalf("quiz task: %+v", quiz)
	}
	raw, _ := json.Marshal(quiz)
	if strings.Contains(string(raw), "Верный вариант") || strings.Contains(string(raw), "correct") {
		t.Fatalf("quiz JSON утекает правильный ответ: %s", raw)
	}
	if res := checker.CheckAnswer(ctx, "quiz", 1, answerInput{Selected: []int{0}}); res.OK || res.Status != statusFailed {
		t.Fatalf("неверный вариант прошёл: %+v", res)
	}
	if res := checker.CheckAnswer(ctx, "quiz", 1, answerInput{Selected: []int{1, 2}}); res.OK {
		t.Fatalf("несколько вариантов в одиночном вопросе прошли: %+v", res)
	}
	if res := checker.CheckAnswer(ctx, "quiz", 1, answerInput{Selected: []int{99}}); res.OK {
		t.Fatalf("индекс вне диапазона прошёл: %+v", res)
	}
	if res := checker.CheckAnswer(ctx, "quiz", 1, answerInput{Selected: []int{1}}); !res.OK || res.Explanation == "" {
		t.Fatalf("верный вариант не прошёл или потерял объяснение: %+v", res)
	}

	multi := reg.genTask("multi", 1)
	if !multi.Multiple {
		t.Fatal("вопрос с двумя верными вариантами должен иметь multiple=true")
	}
	if res := checker.CheckAnswer(ctx, "multi", 1, answerInput{Selected: []int{0}}); res.OK {
		t.Fatalf("неполный мультивыбор прошёл: %+v", res)
	}
	if res := checker.CheckAnswer(ctx, "multi", 1, answerInput{Selected: []int{2, 0, 2}}); res.OK {
		t.Fatalf("мультивыбор с повтором прошёл: %+v", res)
	}
	if res := checker.CheckAnswer(ctx, "multi", 1, answerInput{Selected: []int{2, 0}}); !res.OK {
		t.Fatalf("мультивыбор не прошёл: %+v", res)
	}

	text := reg.genTask("text", 1)
	raw, _ = json.Marshal(text)
	if strings.Contains(string(raw), "Один проход") || strings.Contains(string(raw), `"answers"`) {
		t.Fatalf("text JSON утекает ответ или объяснение: %s", raw)
	}
	if res := checker.CheckAnswer(ctx, "text", 1, answerInput{Answer: "  o( N ) "}); !res.OK || res.Explanation == "" {
		t.Fatalf("эквивалентная запись ответа не прошла: %+v", res)
	}
	if res := checker.CheckAnswer(ctx, "text", 1, answerInput{Answer: "`O(n)`"}); !res.OK {
		t.Fatalf("ответ в бэктиках не прошёл: %+v", res)
	}
	if res := checker.CheckAnswer(ctx, "text", 1, answerInput{Answer: "O(n^2)"}); res.OK || res.Status != statusFailed {
		t.Fatalf("неверный ответ прошёл: %+v", res)
	}
	if res := checker.CheckAnswer(ctx, "text", 1, answerInput{Answer: "n"}); res.OK || len(res.Errors) == 0 || !strings.Contains(res.Errors[0], "формат") {
		t.Fatalf("проверка формата не сработала: %+v", res)
	}
	if res := checker.CheckAnswer(ctx, "text", 1, answerInput{}); res.OK {
		t.Fatalf("пустой ответ прошёл: %+v", res)
	}
	if res := checker.CheckAnswer(ctx, "text", 1, answerInput{Answer: strings.Repeat("x", maxTextAnswerBytes+1)}); res.OK {
		t.Fatalf("слишком длинный ответ прошёл: %+v", res)
	}
	if exec.callCount() != 0 {
		t.Fatalf("quiz/text не должны обращаться к песочнице, вызовов: %d", exec.callCount())
	}
}

func TestServerChecksTextAnswerWithoutPlayground(t *testing.T) {
	t.Setenv("GOST_SESSION_SECRET", strings.Repeat("s", 64))
	reg := mustRegistry(t)
	exec := &fakeExecutor{resp: &playResponse{Status: 0}}
	srv := newServerWithExecutor(reg, exec)
	// Локальная проверка text не должна занимать слот компилятора.
	for i := 0; i < cap(srv.checkSem); i++ {
		srv.checkSem <- struct{}{}
	}
	ts := httptest.NewServer(srv.routes())
	defer ts.Close()

	_, body := doReq(t, http.MethodPost, ts.URL+"/api/session", map[string]any{"clientKey": "complexity-client"}, nil)
	var created sessionResp
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatal(err)
	}
	hdr := map[string]string{"X-Gost-Session": created.SessionID, "X-Gost-Client": created.ClientKey}

	code, body := doReq(t, http.MethodGet, ts.URL+"/api/session?topic=complexity&size=1", nil, hdr)
	if code != http.StatusOK {
		t.Fatalf("build complexity: %d %s", code, body)
	}
	var built struct {
		SessionID string  `json:"sessionId"`
		Tasks     []*Task `json:"tasks"`
	}
	if err := json.Unmarshal(body, &built); err != nil || len(built.Tasks) != 1 {
		t.Fatalf("bad build resp: %v %s", err, body)
	}
	task := built.Tasks[0]
	if task.Type != taskTypeText {
		t.Fatalf("ожидалось text-задание, получено %q", task.Type)
	}
	hdr["X-Gost-Session"] = built.SessionID

	// Билет по-прежнему обязателен и привязан к заданию.
	code, _ = doReq(t, http.MethodPost, ts.URL+"/api/check", map[string]any{
		"topic": task.Topic, "seed": task.Seed, "answer": "O(n)", "ticket": "forged.forged",
	}, hdr)
	if code != http.StatusForbidden {
		t.Fatalf("поддельный билет: ожидался 403, получено %d", code)
	}

	// Достаём эталонный ответ из реестра — клиент его не видит.
	ref := reg.genTask(task.Topic, task.Seed)
	code, body = doReq(t, http.MethodPost, ts.URL+"/api/check", map[string]any{
		"topic": task.Topic, "seed": task.Seed, "answer": ref.answers[0], "ticket": task.Ticket,
	}, hdr)
	if code != http.StatusOK {
		t.Fatalf("check text: %d %s", code, body)
	}
	var res CheckResult
	if err := json.Unmarshal(body, &res); err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.Status != statusPassed || res.Explanation == "" {
		t.Fatalf("верный text-ответ не прошёл: %+v", res)
	}
	if exec.callCount() != 0 {
		t.Fatal("проверка text-задания не должна вызывать песочницу")
	}
}
