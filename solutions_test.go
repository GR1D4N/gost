package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Эталонные решения для контрольной выборки шаблонов: каждое обязано
// пройти AST-проверки и настоящие тесты задания локально (go test),
// ровно как это сделает песочница в проде.
var referenceSolutions = map[string]string{
	"funcs/func-add":           "package main\n\nfunc Add(a, b int) int { return a + b }\n",
	"funcs/func-recursion":     "package main\n\nfunc FactorialRec(n int) int {\n if n <= 1 { return 1 }\n return n * FactorialRec(n-1)\n}\n",
	"slices/slice-sum":         "package main\n\nfunc SumSlice(nums []int) int {\n total := 0\n for _, v := range nums { total += v }\n return total\n}\n",
	"loops/loop-sum":           "package main\n\nfunc SumTo(n int) int {\n total := 0\n for i := 1; i <= n; i++ { total += i }\n return total\n}\n",
	"conditions/cond-max":      "package main\n\nfunc Max(a, b int) int {\n if a > b { return a }\n return b\n}\n",
	"structs/struct-embed":     "package main\n\ntype User struct {\n Name string\n Age int\n}\n\ntype Employee struct {\n User\n Salary int\n}\n",
	"errors/err-wrap":          "package main\n\nimport (\n \"errors\"\n \"fmt\"\n)\n\nvar ErrInvalid = errors.New(\"invalid input\")\n\nfunc WrapError(err error) error {\n return fmt.Errorf(\"operation failed: %w\", err)\n}\n",
	"concurrency/conc-counter": "package main\n\nimport \"sync\"\n\ntype SafeCounter struct {\n mu sync.Mutex\n value int\n}\n\nfunc (c *SafeCounter) Inc() {\n c.mu.Lock()\n defer c.mu.Unlock()\n c.value++\n}\n\nfunc (c *SafeCounter) Value() int {\n c.mu.Lock()\n defer c.mu.Unlock()\n return c.value\n}\n",
	"pointers/ptr-double":      "package main\n\nfunc Double(p *int) { *p *= 2 }\n",
	"interfaces/iface-shape":   "package main\n\ntype Shape interface {\n Area() float64\n}\n",
}

func TestReferenceSolutionsPassHiddenTestsLocally(t *testing.T) {
	reg := mustRegistry(t)
	fake := &fakeExecutor{resp: &playResponse{Status: 0}}
	checker := newCheckerWithExecutor(reg, fake)

	for templateID, code := range referenceSolutions {
		t.Run(templateID, func(t *testing.T) {
			topic, _, _ := strings.Cut(templateID, "/")
			task := findTask(t, reg, topic, templateID)

			out := checker.checkTask(context.Background(), task, code)
			if !out.OK {
				t.Fatalf("AST-проверки отклонили эталонное решение: %v", out.Errors)
			}
			if task.testSrc == "" {
				t.Skip("у задания нет тестов для локального прогона")
			}
			runTaskTestsLocally(t, task, code)
		})
	}
}

func runTaskTestsLocally(t *testing.T, task *Task, code string) {
	t.Helper()
	dir := t.TempDir()
	src, _ := ensurePackage(code)
	files := map[string]string{
		"go.mod":           "module solution\n\ngo 1.24\n",
		"solution.go":      src,
		"solution_test.go": task.testSrc,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", "-timeout", "30s", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOFLAGS=-mod=mod", "CGO_ENABLED=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("локальные тесты задания %s упали: %v\n%s", task.id, err, out)
	}
}
