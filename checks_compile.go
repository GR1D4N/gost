package main

import (
	"fmt"
	"strconv"
)

// knownNodes перечисляет конструкции, которые можно требовать в JSON
// через "kind": "node".
var knownNodes = map[string]bool{
	"if":          true,
	"switch":      true,
	"typeswitch":  true,
	"for":         true,
	"range":       true,
	"go":          true,
	"select":      true,
	"chan":        true,
	"funclit":     true,
	"slice":       true,
	"and":         true,
	"defer":       true,
	"label":       true,
	"goto":        true,
	"typeassert":  true,
	"fallthrough": true,
	"composite":   true,
}

// compileChecks превращает описания из JSON в готовые функции проверки.
// Делается один раз при загрузке заданий, поэтому в запросе нет ни разбора
// JSON, ни поиска по файлам.
func compileChecks(specs []checkSpec) ([]checkFn, error) {
	out := make([]checkFn, 0, len(specs))
	for i, spec := range specs {
		fn, err := compileCheck(spec)
		if err != nil {
			return nil, fmt.Errorf("проверка #%d (%s): %w", i+1, spec.Kind, err)
		}
		out = append(out, fn)
	}
	return out, nil
}

func compileCheck(s checkSpec) (checkFn, error) {
	switch s.Kind {
	case "var":
		if err := requireNameValueType(s); err != nil {
			return nil, err
		}
		return checkVar(s.Name, s.Type, s.Value), nil

	case "const":
		if err := requireName(s); err != nil {
			return nil, err
		}
		if s.Value == "" {
			return nil, fmt.Errorf("не задано value")
		}
		return checkConst(s.Name, s.Value), nil

	case "shortVar":
		if err := requireName(s); err != nil {
			return nil, err
		}
		val, err := strconv.Atoi(s.Value)
		if err != nil {
			return nil, fmt.Errorf("value должно быть целым числом, получено %q", s.Value)
		}
		return checkShortVar(s.Name, val), nil

	case "varExists":
		if err := requireName(s); err != nil {
			return nil, err
		}
		if s.Type == "" {
			return nil, fmt.Errorf("не задан type")
		}
		msg := s.Message
		if msg == "" {
			msg = fmt.Sprintf("Объяви переменную `%s` типа `%s`.", s.Name, s.Type)
		}
		return checkVarExists(s.Name, s.Type, msg), nil

	case "func":
		if err := requireName(s); err != nil {
			return nil, err
		}
		return checkFunc(s.Name, s.Params, s.Results), nil

	case "method":
		if err := requireName(s); err != nil {
			return nil, err
		}
		if s.Receiver == "" {
			return nil, fmt.Errorf("не задан receiver")
		}
		return checkMethod(s.Receiver, s.Name, s.Params, s.Results, s.Pointer), nil

	case "struct":
		if err := requireName(s); err != nil {
			return nil, err
		}
		if s.Fields == nil {
			return nil, fmt.Errorf("не заданы fields")
		}
		return checkStruct(s.Name, s.Fields), nil

	case "embedded":
		if err := requireName(s); err != nil {
			return nil, err
		}
		if s.Embedded == "" {
			return nil, fmt.Errorf("не задан embedded")
		}
		return checkEmbedded(s.Name, s.Embedded), nil

	case "interface":
		if err := requireName(s); err != nil {
			return nil, err
		}
		if s.Methods == nil {
			return nil, fmt.Errorf("не заданы methods")
		}
		return checkInterface(s.Name, s.Methods), nil

	case "typeExists":
		if err := requireName(s); err != nil {
			return nil, err
		}
		return checkTypeExists(s.Name), nil

	case "node":
		if s.Function == "" {
			return nil, fmt.Errorf("не задан function")
		}
		if len(s.Nodes) == 0 {
			return nil, fmt.Errorf("не заданы nodes")
		}
		for _, node := range s.Nodes {
			if !knownNodes[node] {
				return nil, fmt.Errorf("неизвестная конструкция %q", node)
			}
		}
		if s.Message == "" {
			return nil, fmt.Errorf("не задан message")
		}
		return checkNodesInFunc(s.Function, s.Nodes, s.Message), nil

	case "call":
		if s.Package == "" || s.Function == "" {
			return nil, fmt.Errorf("нужны package и function")
		}
		if s.Message == "" {
			return nil, fmt.Errorf("не задан message")
		}
		return checkCall(s.Package, s.Function, s.Message), nil

	case "builtin":
		if s.Function == "" {
			return nil, fmt.Errorf("не задан function")
		}
		if s.Message == "" {
			return nil, fmt.Errorf("не задан message")
		}
		return checkBuiltinCall(s.Function, s.Message), nil

	case "recursion":
		if s.Function == "" {
			return nil, fmt.Errorf("не задан function")
		}
		return checkRecursion(s.Function), nil

	case "commaOK":
		if s.Message == "" {
			return nil, fmt.Errorf("не задан message")
		}
		return checkCommaOK(s.Message), nil

	case "mapType":
		if s.Type == "" {
			return nil, fmt.Errorf("не задан type")
		}
		if s.Message == "" {
			return nil, fmt.Errorf("не задан message")
		}
		return checkMapType(s.Type, s.Message), nil

	case "formatW":
		if s.Message == "" {
			return nil, fmt.Errorf("не задан message")
		}
		return checkFormatW(s.Message), nil

	case "methodCall":
		if s.Function == "" || s.Receiver == "" || s.Method == "" {
			return nil, fmt.Errorf("нужны function, receiver и method")
		}
		if s.Message == "" {
			return nil, fmt.Errorf("не задан message")
		}
		return checkMethodCallInFunc(s.Function, s.Receiver, s.Method, s.Message), nil
	}
	return nil, fmt.Errorf("неизвестный тип проверки")
}

func requireName(s checkSpec) error {
	if s.Name == "" {
		return fmt.Errorf("не задан name")
	}
	return nil
}

func requireNameValueType(s checkSpec) error {
	if err := requireName(s); err != nil {
		return err
	}
	if s.Type == "" {
		return fmt.Errorf("не задан type")
	}
	if s.Value == "" {
		return fmt.Errorf("не задано value")
	}
	return nil
}
