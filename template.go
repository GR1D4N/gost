package main

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Шаблон задания — это обычный JSON, в строках которого встречаются
// подстановки {{name}}. Значения берутся из одного из элементов values.
// Элемент values — набор подстановок; значение может быть литералом или
// директивой рандомизации вида {"$int": [1, 100]}.
var placeholderRE = regexp.MustCompile(`\{\{\s*([A-Za-z0-9_.-]+)\s*\}\}`)

type renderedTemplate struct {
	prompt       string
	requirements []string
	starter      string
	checks       []checkSpec
	testSrc      string
	options      []string
	answers      []string
	snippet      string
	placeholder  string
	explanation  string
}

// resolveValues превращает набор из values в готовые строки подстановки.
// Ключи обходятся в отсортированном порядке, чтобы результат зависел только
// от seed, а не от порядка обхода map.
func resolveValues(set map[string]any, rnd *rand.Rand) (map[string]string, error) {
	out := make(map[string]string, len(set))
	for _, key := range sortedKeys(set) {
		text, err := resolveTemplateValue(set[key], rnd)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		out[key] = text
	}
	return out, nil
}

func resolveTemplateValue(v any, rnd *rand.Rand) (string, error) {
	switch x := v.(type) {
	case nil:
		return "", nil
	case string:
		return x, nil
	case bool:
		return strconv.FormatBool(x), nil
	case float64:
		return formatNumber(x), nil
	case []any:
		parts := make([]string, 0, len(x))
		for _, item := range x {
			text, err := resolveTemplateValue(item, rnd)
			if err != nil {
				return "", err
			}
			parts = append(parts, text)
		}
		return strings.Join(parts, ", "), nil
	case map[string]any:
		if len(x) != 1 {
			return "", errors.New("директива должна быть объектом с единственным ключом вида $int")
		}
		for key, arg := range x {
			if !strings.HasPrefix(key, "$") {
				return "", fmt.Errorf("неизвестное значение %q; для рандомизации нужен ключ вида $int", key)
			}
			return applyDirective(key, arg, rnd)
		}
	}
	return "", fmt.Errorf("неподдерживаемое значение типа %T", v)
}

func applyDirective(name string, arg any, rnd *rand.Rand) (string, error) {
	switch name {
	case "$int":
		min, max, err := intRange(arg)
		if err != nil {
			return "", err
		}
		return strconv.Itoa(min + rnd.Intn(max-min+1)), nil

	case "$float":
		min, max, err := floatRange(arg)
		if err != nil {
			return "", err
		}
		return formatFloat(min + rnd.Float64()*(max-min)), nil

	case "$bool":
		if arg == nil {
			if rnd.Intn(2) == 0 {
				return "false", nil
			}
			return "true", nil
		}
		values, err := anySlice(arg)
		if err != nil || len(values) == 0 {
			return "", errors.New("$bool ожидает непустой массив или отсутствие аргумента")
		}
		chosen := values[rnd.Intn(len(values))]
		b, ok := chosen.(bool)
		if !ok {
			return "", errors.New("$bool принимает только true/false")
		}
		return strconv.FormatBool(b), nil

	case "$pick":
		values, err := anySlice(arg)
		if err != nil || len(values) == 0 {
			return "", errors.New("$pick ожидает непустой массив значений")
		}
		return resolveTemplateValue(values[rnd.Intn(len(values))], rnd)

	case "$string":
		values, err := anySlice(arg)
		if err != nil || len(values) == 0 {
			return "", errors.New("$string ожидает непустой массив строк")
		}
		raw, ok := values[rnd.Intn(len(values))].(string)
		if !ok {
			return "", errors.New("$string принимает только строки")
		}
		return strconv.Quote(raw), nil

	case "$sliceInt":
		obj, ok := arg.(map[string]any)
		if !ok {
			return "", errors.New("$sliceInt ожидает объект {min,max,countMin,countMax}")
		}
		min, err := intField(obj, "min")
		if err != nil {
			return "", err
		}
		max, err := intField(obj, "max")
		if err != nil {
			return "", err
		}
		countMin, err := intField(obj, "countMin")
		if err != nil {
			return "", err
		}
		countMax, err := intField(obj, "countMax")
		if err != nil {
			return "", err
		}
		if min > max || countMin < 0 || countMax < countMin {
			return "", errors.New("некорректные границы $sliceInt")
		}
		count := countMin
		if countMax > countMin {
			count += rnd.Intn(countMax - countMin + 1)
		}
		items := make([]string, 0, count)
		for i := 0; i < count; i++ {
			items = append(items, strconv.Itoa(min+rnd.Intn(max-min+1)))
		}
		return "[]int{" + strings.Join(items, ", ") + "}", nil
	}
	return "", fmt.Errorf("неизвестная директива %q", name)
}

func intRange(arg any) (int, int, error) {
	values, err := anySlice(arg)
	if err != nil || len(values) != 2 {
		return 0, 0, errors.New("$int ожидает [min, max]")
	}
	min, err := toInt(values[0])
	if err != nil {
		return 0, 0, err
	}
	max, err := toInt(values[1])
	if err != nil {
		return 0, 0, err
	}
	if min > max {
		return 0, 0, errors.New("$int: min больше max")
	}
	return min, max, nil
}

func floatRange(arg any) (float64, float64, error) {
	values, err := anySlice(arg)
	if err != nil || len(values) != 2 {
		return 0, 0, errors.New("$float ожидает [min, max]")
	}
	min, err := toFloat(values[0])
	if err != nil {
		return 0, 0, err
	}
	max, err := toFloat(values[1])
	if err != nil {
		return 0, 0, err
	}
	if min > max {
		return 0, 0, errors.New("$float: min больше max")
	}
	return min, max, nil
}

func intField(obj map[string]any, key string) (int, error) {
	v, ok := obj[key]
	if !ok {
		return 0, fmt.Errorf("$sliceInt: нет поля %q", key)
	}
	return toInt(v)
}

func anySlice(arg any) ([]any, error) {
	values, ok := arg.([]any)
	if !ok {
		return nil, errors.New("ожидался массив")
	}
	return values, nil
}

func toInt(v any) (int, error) {
	f, ok := v.(float64)
	if !ok || f != math.Trunc(f) {
		return 0, errors.New("ожидалось целое число")
	}
	return int(f), nil
}

func toFloat(v any) (float64, error) {
	f, ok := v.(float64)
	if !ok {
		return 0, errors.New("ожидалось число")
	}
	return f, nil
}

func formatNumber(f float64) string {
	if f == math.Trunc(f) {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

func formatFloat(f float64) string {
	s := strconv.FormatFloat(f, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}

// expand подставляет значения в одну строку. Пропущенный ключ — ошибка:
// шаблон должен быть полностью заполнен для каждого набора values.
func expand(s string, subs map[string]string) (string, error) {
	var missing string
	out := placeholderRE.ReplaceAllStringFunc(s, func(match string) string {
		key := strings.TrimSpace(match[2 : len(match)-2])
		if value, ok := subs[key]; ok {
			return value
		}
		missing = key
		return match
	})
	if missing != "" {
		return "", fmt.Errorf("нет значения для {{%s}}", missing)
	}
	return out, nil
}

func expandStringSlice(items []string, subs map[string]string) ([]string, error) {
	if items == nil {
		return nil, nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		text, err := expand(item, subs)
		if err != nil {
			return nil, err
		}
		out = append(out, text)
	}
	return out, nil
}

func expandMap(m map[string]string, subs map[string]string) (map[string]string, error) {
	if m == nil {
		return nil, nil
	}
	out := make(map[string]string, len(m))
	for key, value := range m {
		k, err := expand(key, subs)
		if err != nil {
			return nil, err
		}
		v, err := expand(value, subs)
		if err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, nil
}

func renderCheck(spec checkSpec, subs map[string]string) (checkSpec, error) {
	var err error
	one := func(s string) string {
		if err != nil {
			return s
		}
		var out string
		out, err = expand(s, subs)
		return out
	}
	out := checkSpec{
		Kind:     spec.Kind,
		Name:     one(spec.Name),
		Type:     one(spec.Type),
		Value:    one(spec.Value),
		Pointer:  spec.Pointer,
		Embedded: one(spec.Embedded),
		Receiver: one(spec.Receiver),
		Method:   one(spec.Method),
		Function: one(spec.Function),
		Package:  one(spec.Package),
		Call:     one(spec.Call),
		Message:  one(spec.Message),
	}
	if out.Params, err = expandStringSlice(spec.Params, subs); err != nil {
		return checkSpec{}, err
	}
	if out.Results, err = expandStringSlice(spec.Results, subs); err != nil {
		return checkSpec{}, err
	}
	if out.Nodes, err = expandStringSlice(spec.Nodes, subs); err != nil {
		return checkSpec{}, err
	}
	if out.Fields, err = expandMap(spec.Fields, subs); err != nil {
		return checkSpec{}, err
	}
	if out.Methods, err = expandMap(spec.Methods, subs); err != nil {
		return checkSpec{}, err
	}
	return out, err
}

// collectPlaceholders собирает все ключи, которые встречаются в шаблоне.
func collectPlaceholders(spec templateSpec, testSrc string) []string {
	seen := map[string]bool{}
	add := func(s string) {
		for _, match := range placeholderRE.FindAllStringSubmatch(s, -1) {
			seen[match[1]] = true
		}
	}
	add(spec.Prompt)
	add(spec.Starter)
	add(spec.Snippet)
	add(spec.Placeholder)
	add(spec.Explanation)
	for _, req := range spec.Requirements {
		add(req)
	}
	for _, option := range spec.Options {
		add(option)
	}
	for _, answer := range spec.Answers {
		add(answer)
	}
	add(testSrc)
	for _, check := range spec.Checks {
		for _, s := range []string{
			check.Name, check.Type, check.Value, check.Embedded,
			check.Receiver, check.Method, check.Function,
			check.Package, check.Call, check.Message,
		} {
			add(s)
		}
		for _, list := range [][]string{check.Params, check.Results, check.Nodes} {
			for _, s := range list {
				add(s)
			}
		}
		for _, m := range []map[string]string{check.Fields, check.Methods} {
			for key, value := range m {
				add(key)
				add(value)
			}
		}
	}
	keys := make([]string, 0, len(seen))
	for key := range seen {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
