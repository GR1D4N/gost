package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

type checkCtx struct {
	src  string
	fset *token.FileSet
	file *ast.File
	info *types.Info
}

type astNode struct {
	Node ast.Node
	Kind string
}

func ensurePackage(code string) (string, int) {
	src := strings.TrimPrefix(code, "\ufeff")
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, "solution.go", src, parser.PackageClauseOnly); err == nil {
		return src, 0
	}
	return "package main\n\n" + src, 2
}

func typeInfo(fset *token.FileSet, file *ast.File) *types.Info {
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := types.Config{
		Importer: importer.Default(),
		Error:    func(error) {},
	}
	_, _ = conf.Check(file.Name.Name, fset, []*ast.File{file}, info)
	return info
}

func formatParseErrors(err error, offset int) []string {
	var list scanner.ErrorList
	if errors.As(err, &list) {
		out := make([]string, 0, len(list))
		for i, e := range list {
			if i >= 6 {
				out = append(out, "…")
				break
			}
			line := e.Pos.Line - offset
			if line < 1 {
				line = 1
			}
			out = append(out, fmt.Sprintf("Строка %d: %s", line, e.Msg))
		}
		if len(out) > 0 {
			return out
		}
	}
	return []string{err.Error()}
}

func dedupeErrors(errs []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(errs))
	for _, e := range errs {
		e = strings.TrimSpace(e)
		if e == "" || seen[e] {
			continue
		}
		seen[e] = true
		out = append(out, e)
	}
	return out
}

// ---------- поиск объявлений и типов ----------

type declRef struct {
	ident        *ast.Ident
	value        ast.Expr
	explicitType ast.Expr
	kind         string // var, const, short
	pkg          bool   // объявление на уровне пакета (не внутри функции)
}

// findPackageDecl ищет объявление только на уровне пакета: перебор
// только top-level GenDecl гарантирует, что локальная переменная с тем
// же именем (в т.ч. внутри функции-литерала) не подменит пакетную.
func findPackageDecl(file *ast.File, name string) *declRef {
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || (gd.Tok != token.VAR && gd.Tok != token.CONST) {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, id := range vs.Names {
				if id.Name != name {
					continue
				}
				ref := &declRef{ident: id, explicitType: vs.Type, kind: "var", pkg: true}
				if gd.Tok == token.CONST {
					ref.kind = "const"
				}
				if i < len(vs.Values) {
					ref.value = vs.Values[i]
				}
				return ref
			}
		}
	}
	return nil
}

// findShortVarInFunc ищет короткое объявление непосредственно в теле
// функции funcName, не спускаясь во вложенные функции-литералы.
func findShortVarInFunc(file *ast.File, funcName, name string) *declRef {
	fn := findFunc(file, funcName, false)
	if fn == nil || fn.Body == nil {
		return nil
	}
	var found *declRef
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if found != nil || n == nil {
			return false
		}
		if _, ok := n.(*ast.FuncLit); ok {
			return false // вложенная анонимная функция — не тело main
		}
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Tok != token.DEFINE {
			return true
		}
		for i, lhs := range as.Lhs {
			id, ok := lhs.(*ast.Ident)
			if !ok || id.Name != name {
				continue
			}
			ref := &declRef{ident: id, kind: "short"}
			if i < len(as.Rhs) {
				ref.value = as.Rhs[i]
			} else if len(as.Rhs) == 1 {
				ref.value = as.Rhs[0]
			}
			found = ref
			return false
		}
		return true
	})
	return found
}

func findDecl(file *ast.File, name string) *declRef {
	var found *declRef

	ast.Inspect(file, func(n ast.Node) bool {
		if found != nil {
			return false
		}
		switch x := n.(type) {
		case *ast.GenDecl:
			if x.Tok != token.VAR && x.Tok != token.CONST {
				return true
			}
			for _, spec := range x.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, id := range vs.Names {
					if id.Name != name {
						continue
					}
					ref := &declRef{ident: id, explicitType: vs.Type, kind: "var"}
					if x.Tok == token.CONST {
						ref.kind = "const"
					}
					if i < len(vs.Values) {
						ref.value = vs.Values[i]
					}
					found = ref
					return false
				}
			}
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE {
				return true
			}
			for i, lhs := range x.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || id.Name != name {
					continue
				}
				ref := &declRef{ident: id, kind: "short"}
				if i < len(x.Rhs) {
					ref.value = x.Rhs[i]
				} else if len(x.Rhs) == 1 {
					ref.value = x.Rhs[0]
				}
				found = ref
				return false
			}
		}
		return true
	})

	return found
}

func (c *checkCtx) declTypeText(ref *declRef) string {
	if ref == nil {
		return ""
	}
	if obj := c.info.Defs[ref.ident]; obj != nil {
		// Если импорт не разрешился, type checker помечает тип как
		// invalidtype. Такой ответ бесполезен — выводим тип из AST.
		if text := normalizeType(obj.Type().String()); !isInvalidType(text) {
			return text
		}
	}
	if ref.explicitType != nil {
		return normalizeType(exprText(ref.explicitType))
	}
	if ref.value != nil {
		return normalizeType(inferExprType(ref.value))
	}
	return ""
}

func isInvalidType(t string) bool {
	return t == "" || strings.Contains(t, "invalidtype")
}

func inferExprType(e ast.Expr) string {
	if t := inferLiteralType(e); t != "" {
		return t
	}
	switch x := e.(type) {
	case *ast.CallExpr:
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				switch id.Name + "." + sel.Sel.Name {
				case "errors.New", "errors.Join", "fmt.Errorf":
					return "error"
				}
			}
		}
	case *ast.ParenExpr:
		return inferExprType(x.X)
	case *ast.UnaryExpr:
		if x.Op == token.AND {
			if t := inferExprType(x.X); t != "" {
				return "*" + t
			}
		}
	}
	return ""
}

func quote(s string) string {
	return fmt.Sprintf("%q", s)
}

func (c *checkCtx) declValue(ref *declRef) (string, bool) {
	if ref == nil {
		return "", false
	}
	// Для констант берём значение из объекта: так корректно работают `iota`
	// и неявное повторение выражения в const-блоке.
	if obj, ok := c.info.Defs[ref.ident]; ok {
		if cst, ok := obj.(*types.Const); ok && cst.Val() != nil {
			v := cst.Val()
			if v.Kind() == constant.String {
				return quote(constant.StringVal(v)), true
			}
			return v.String(), true
		}
	}
	if ref.value == nil {
		return "", false
	}
	if tv, ok := c.info.Types[ref.value]; ok && tv.Value != nil {
		v := tv.Value
		if v.Kind() == constant.String {
			return quote(constant.StringVal(v)), true
		}
		return v.String(), true
	}
	return normalizeType(exprText(ref.value)), true
}

func inferLiteralType(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.BasicLit:
		switch x.Kind {
		case token.INT:
			return "int"
		case token.FLOAT:
			return "float64"
		case token.STRING:
			return "string"
		case token.CHAR:
			return "rune"
		}
	case *ast.Ident:
		if x.Name == "true" || x.Name == "false" {
			return "bool"
		}
	}
	return ""
}

func exprText(e ast.Expr) string {
	if e == nil {
		return ""
	}
	return types.ExprString(e)
}

func normalizeType(s string) string {
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "interface{}", "any")
	return s
}

func typesEqual(a, b string) bool {
	return normalizeType(a) == normalizeType(b)
}

func valueEqual(got, want string) bool {
	if strings.TrimSpace(got) == strings.TrimSpace(want) {
		return true
	}
	g, err1 := strconv.ParseFloat(strings.TrimSpace(got), 64)
	w, err2 := strconv.ParseFloat(strings.TrimSpace(want), 64)
	if err1 == nil && err2 == nil {
		return g == w
	}
	return false
}

// ---------- проверки переменных и констант ----------

func checkVar(name, typ, value string) checkFn {
	return func(c *checkCtx) []string {
		ref := findPackageDecl(c.file, name)
		if ref == nil {
			if findDecl(c.file, name) != nil {
				return []string{fmt.Sprintf("`%s` должна быть объявлена на уровне пакета, а не внутри функции.", name)}
			}
			return []string{fmt.Sprintf("Не найдена переменная `%s`.", name)}
		}
		if ref.kind == "const" {
			return []string{fmt.Sprintf("`%s` объявлена как константа, а нужна переменная.", name)}
		}
		var errs []string
		if got := c.declTypeText(ref); !typesEqual(got, typ) {
			errs = append(errs, fmt.Sprintf("У `%s` тип `%s`, а ожидается `%s`.", name, displayType(got), typ))
		}
		got, ok := c.declValue(ref)
		if !ok || !valueEqual(got, value) {
			errs = append(errs, fmt.Sprintf("У `%s` значение `%s`, а ожидается `%s`.", name, displayType(got), value))
		}
		return errs
	}
}

func checkConst(name, value string) checkFn {
	return func(c *checkCtx) []string {
		ref := findPackageDecl(c.file, name)
		if ref == nil {
			if findDecl(c.file, name) != nil {
				return []string{fmt.Sprintf("`%s` должна быть объявлена на уровне пакета, а не внутри функции.", name)}
			}
			return []string{fmt.Sprintf("Не найдена константа `%s`.", name)}
		}
		if ref.kind != "const" {
			return []string{fmt.Sprintf("`%s` должна быть объявлена через `const`.", name)}
		}
		got, ok := c.declValue(ref)
		if !ok || !valueEqual(got, value) {
			return []string{fmt.Sprintf("У константы `%s` значение `%s`, а ожидается `%s`.", name, displayType(got), value)}
		}
		return nil
	}
}

func checkShortVar(name string, value int) checkFn {
	return func(c *checkCtx) []string {
		ref := findShortVarInFunc(c.file, "main", name)
		if ref == nil {
			if any := findDecl(c.file, name); any != nil {
				if any.kind != "short" {
					return []string{fmt.Sprintf("Используй короткое объявление `%s := ...` внутри функции `main`.", name)}
				}
				return []string{"Объявление должно находиться непосредственно внутри функции `main`, а не во вложенной функции."}
			}
			return []string{fmt.Sprintf("Не найдена переменная `%s`.", name)}
		}
		var errs []string
		if got := c.declTypeText(ref); !typesEqual(got, "int") {
			errs = append(errs, fmt.Sprintf("У `%s` тип `%s`, а ожидается `int`.", name, displayType(got)))
		}
		got, ok := c.declValue(ref)
		if !ok || !valueEqual(got, strconv.Itoa(value)) {
			errs = append(errs, fmt.Sprintf("У `%s` значение `%s`, а ожидается `%d`.", name, displayType(got), value))
		}
		return errs
	}
}

func checkVarExists(name, typ, msg string) checkFn {
	return func(c *checkCtx) []string {
		ref := findPackageDecl(c.file, name)
		if ref == nil {
			if findDecl(c.file, name) != nil {
				return []string{fmt.Sprintf("`%s` должна быть объявлена на уровне пакета, а не внутри функции.", name)}
			}
			return []string{msg}
		}
		if got := c.declTypeText(ref); !typesEqual(got, typ) {
			return []string{fmt.Sprintf("У `%s` тип `%s`, а ожидается `%s`.", name, displayType(got), typ)}
		}
		return nil
	}
}

func displayType(t string) string {
	if isInvalidType(strings.TrimSpace(t)) {
		return "неизвестен"
	}
	return t
}

// ---------- проверки функций и методов ----------

func checkFunc(name string, params, results []string) checkFn {
	return func(c *checkCtx) []string {
		fn := findFunc(c.file, name, false)
		if fn == nil {
			return []string{fmt.Sprintf("Не найдена функция `%s`.", name)}
		}
		return compareSignature("функции", name, fn.Type, params, results)
	}
}

func checkMethod(recv, name string, params, results []string, pointer *bool) checkFn {
	return func(c *checkCtx) []string {
		fn := findMethod(c.file, recv, name)
		if fn == nil {
			return []string{fmt.Sprintf("Не найден метод `%s` у типа `%s`.", name, recv)}
		}
		errs := compareSignature("метода", name, fn.Type, params, results)
		gotPtr := receiverIsPointer(fn)
		if pointer != nil && gotPtr != *pointer {
			if *pointer {
				errs = append(errs, fmt.Sprintf("Метод `%s` должен иметь указательный получатель `*%s`.", name, recv))
			} else {
				errs = append(errs, fmt.Sprintf("Метод `%s` должен иметь получатель-значение `%s`.", name, recv))
			}
		}
		return errs
	}
}

func findFunc(file *ast.File, name string, withRecv bool) *ast.FuncDecl {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name != name {
			continue
		}
		if withRecv == (fn.Recv != nil) {
			return fn
		}
	}
	return nil
}

// findCallable ищет функцию или метод по имени — для проверок конструкций,
// которым не важен вид получателя.
func findCallable(file *ast.File, name string) *ast.FuncDecl {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if ok && fn.Name.Name == name && fn.Body != nil {
			return fn
		}
	}
	return nil
}

func findMethod(file *ast.File, recv, name string) *ast.FuncDecl {
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != name {
			continue
		}
		if receiverName(fn) == recv {
			return fn
		}
	}
	return nil
}

func receiverName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	t := fn.Recv.List[0].Type
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	return exprText(t)
}

func receiverIsPointer(fn *ast.FuncDecl) bool {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return false
	}
	_, ok := fn.Recv.List[0].Type.(*ast.StarExpr)
	return ok
}

func compareSignature(kind, name string, ft *ast.FuncType, params, results []string) []string {
	gotParams := flattenFields(ft.Params)
	gotResults := flattenFields(ft.Results)
	var errs []string
	if !stringSlicesEqual(gotParams, params) {
		errs = append(errs, fmt.Sprintf("Неверные параметры %s `%s`: получено `%s`, ожидалось `%s`.", kind, name, parens(gotParams), parens(params)))
	}
	if !stringSlicesEqual(gotResults, results) {
		errs = append(errs, fmt.Sprintf("Неверные результаты %s `%s`: получено `%s`, ожидалось `%s`.", kind, name, parens(gotResults), parens(results)))
	}
	return errs
}

func flattenFields(fl *ast.FieldList) []string {
	if fl == nil {
		return nil
	}
	out := make([]string, 0, len(fl.List))
	for _, f := range fl.List {
		n := len(f.Names)
		if n == 0 {
			n = 1
		}
		typ := exprText(f.Type)
		if _, ok := f.Type.(*ast.Ellipsis); ok {
			typ = exprText(f.Type)
		}
		for i := 0; i < n; i++ {
			out = append(out, normalizeType(typ))
		}
	}
	return out
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if normalizeType(a[i]) != normalizeType(b[i]) {
			return false
		}
	}
	return true
}

func parens(items []string) string {
	if len(items) == 0 {
		return "()"
	}
	if len(items) == 1 {
		return "(" + items[0] + ")"
	}
	return "(" + strings.Join(items, ", ") + ")"
}

// ---------- структуры и интерфейсы ----------

func checkStruct(name string, fields map[string]string) checkFn {
	return func(c *checkCtx) []string {
		st := findStruct(c.file, name)
		if st == nil {
			return []string{fmt.Sprintf("Не найдена структура `%s`.", name)}
		}
		actual := map[string]string{}
		embedded := map[string]bool{}
		for _, f := range st.Fields.List {
			typ := normalizeType(exprText(f.Type))
			if len(f.Names) == 0 {
				embedded[typ] = true
				continue
			}
			for _, n := range f.Names {
				actual[n.Name] = typ
			}
		}
		var errs []string
		for _, fname := range sortedKeys(fields) {
			want := normalizeType(fields[fname])
			got, ok := actual[fname]
			if !ok {
				if embedded[normalizeType(fname)] {
					continue
				}
				errs = append(errs, fmt.Sprintf("В структуре `%s` нет поля `%s`.", name, fname))
				continue
			}
			if got != want {
				errs = append(errs, fmt.Sprintf("Поле `%s.%s` имеет тип `%s`, а ожидается `%s`.", name, fname, got, want))
			}
		}
		return errs
	}
}

func checkEmbedded(structName, embedded string) checkFn {
	return func(c *checkCtx) []string {
		st := findStruct(c.file, structName)
		if st == nil {
			return []string{fmt.Sprintf("Не найдена структура `%s`.", structName)}
		}
		for _, f := range st.Fields.List {
			if len(f.Names) == 0 && typesEqual(exprText(f.Type), embedded) {
				return nil
			}
		}
		return []string{fmt.Sprintf("Структура `%s` должна встраивать `%s` без имени поля.", structName, embedded)}
	}
}

func findStruct(file *ast.File, name string) *ast.StructType {
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != name {
				continue
			}
			if st, ok := ts.Type.(*ast.StructType); ok {
				return st
			}
		}
	}
	return nil
}

func checkInterface(name string, methods map[string]string) checkFn {
	return func(c *checkCtx) []string {
		iface := findInterface(c.file, name)
		if iface == nil {
			return []string{fmt.Sprintf("Не найден интерфейс `%s`.", name)}
		}
		actual := map[string]string{}
		for _, f := range iface.Methods.List {
			if len(f.Names) == 0 {
				continue
			}
			ft, ok := f.Type.(*ast.FuncType)
			if !ok {
				continue
			}
			actual[f.Names[0].Name] = methodSig(f.Names[0].Name, ft)
		}
		var errs []string
		for _, mname := range sortedKeys(methods) {
			want := methods[mname]
			got, ok := actual[mname]
			if !ok {
				errs = append(errs, fmt.Sprintf("В интерфейсе `%s` нет метода `%s`.", name, mname))
				continue
			}
			if normalizeSig(got) != normalizeSig(want) {
				errs = append(errs, fmt.Sprintf("Метод `%s` имеет сигнатуру `%s`, а ожидается `%s`.", mname, got, want))
			}
		}
		return errs
	}
}

func findInterface(file *ast.File, name string) *ast.InterfaceType {
	for _, d := range file.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != name {
				continue
			}
			if iface, ok := ts.Type.(*ast.InterfaceType); ok {
				return iface
			}
		}
	}
	return nil
}

func methodSig(name string, ft *ast.FuncType) string {
	params := flattenFields(ft.Params)
	results := flattenFields(ft.Results)
	out := name + "(" + strings.Join(params, ", ") + ")"
	switch len(results) {
	case 0:
	case 1:
		out += " " + results[0]
	default:
		out += " (" + strings.Join(results, ", ") + ")"
	}
	return out
}

func normalizeSig(s string) string {
	s = strings.ReplaceAll(s, " ", "")
	return strings.ReplaceAll(s, "interface{}", "any")
}

func checkTypeExists(name string) checkFn {
	return func(c *checkCtx) []string {
		for _, d := range c.file.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if ok && ts.Name.Name == name {
					return nil
				}
			}
		}
		return []string{fmt.Sprintf("Не найден тип `%s`.", name)}
	}
}

// ---------- проверки конструкций ----------

func checkInFunc(name string, pred func(astNode) bool, msg string) checkFn {
	return func(c *checkCtx) []string {
		fn := findCallable(c.file, name)
		if fn == nil || fn.Body == nil {
			return []string{fmt.Sprintf("Не найдена функция `%s`.", name)}
		}
		found := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if found || n == nil {
				return false
			}
			if kind := nodeKind(n); kind != "" && pred(astNode{Node: n, Kind: kind}) {
				found = true
				return false
			}
			return true
		})
		if !found {
			return []string{msg}
		}
		return nil
	}
}

// checkNodesInFunc требует хотя бы одну конструкцию из списка kinds.
func checkNodesInFunc(name string, kinds []string, msg string) checkFn {
	allowed := make(map[string]bool, len(kinds))
	for _, k := range kinds {
		allowed[k] = true
	}
	return checkInFunc(name, func(n astNode) bool { return allowed[n.Kind] }, msg)
}

// checkMethodCallInFunc ищет вызов вида receiver.method(...) внутри функции.
func checkMethodCallInFunc(funcName, receiver, method, msg string) checkFn {
	return func(c *checkCtx) []string {
		fn := findCallable(c.file, funcName)
		if fn == nil || fn.Body == nil {
			return []string{fmt.Sprintf("Не найдена функция `%s`.", funcName)}
		}
		found := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if found || n == nil {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			// Получатель может быть как локальной переменной mu, так и
			// полем c.mu — матчим хвостовой селектор текстового выражения.
			recvText := exprText(sel.X)
			if (recvText == receiver || strings.HasSuffix(recvText, "."+receiver)) && sel.Sel.Name == method {
				found = true
				return false
			}
			return true
		})
		if !found {
			return []string{msg}
		}
		return nil
	}
}

func nodeKind(n ast.Node) string {
	switch x := n.(type) {
	case *ast.IfStmt:
		return "if"
	case *ast.SwitchStmt:
		return "switch"
	case *ast.TypeSwitchStmt:
		return "typeswitch"
	case *ast.ForStmt:
		return "for"
	case *ast.RangeStmt:
		return "range"
	case *ast.GoStmt:
		return "go"
	case *ast.SelectStmt:
		return "select"
	case *ast.ChanType:
		return "chan"
	case *ast.FuncLit:
		return "funclit"
	case *ast.SliceExpr:
		return "slice"
	case *ast.DeferStmt:
		return "defer"
	case *ast.LabeledStmt:
		return "label"
	case *ast.TypeAssertExpr:
		return "typeassert"
	case *ast.CompositeLit:
		return "composite"
	case *ast.BranchStmt:
		switch x.Tok {
		case token.GOTO:
			return "goto"
		case token.FALLTHROUGH:
			return "fallthrough"
		}
	case *ast.BinaryExpr:
		if x.Op == token.LAND {
			return "and"
		}
	}
	return ""
}

func checkCall(pkg, fnName, msg string) checkFn {
	return func(c *checkCtx) []string {
		found := false
		ast.Inspect(c.file, func(n ast.Node) bool {
			if found || n == nil {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, ok := sel.X.(*ast.Ident)
			if ok && id.Name == pkg && sel.Sel.Name == fnName {
				// Локальная переменная с именем пакета — не вызов пакета:
				// если types.Info знает объект и это не *types.PkgName, пропускаем.
				if obj := c.info.Uses[id]; obj != nil {
					if _, isPkg := obj.(*types.PkgName); !isPkg {
						return true
					}
				}
				found = true
				return false
			}
			return true
		})
		if !found {
			return []string{msg}
		}
		return nil
	}
}

func checkBuiltinCall(name, msg string) checkFn {
	return func(c *checkCtx) []string {
		found := false
		ast.Inspect(c.file, func(n ast.Node) bool {
			if found || n == nil {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			id, ok := call.Fun.(*ast.Ident)
			if ok && id.Name == name {
				// Пользовательская функция с именем builtin не засчитывается.
				if obj := c.info.Uses[id]; obj != nil {
					if _, isBuiltin := obj.(*types.Builtin); !isBuiltin {
						return true
					}
				}
				found = true
				return false
			}
			return true
		})
		if !found {
			return []string{msg}
		}
		return nil
	}
}

func checkRecursion(fnName string) checkFn {
	return func(c *checkCtx) []string {
		fn := findFunc(c.file, fnName, false)
		if fn == nil || fn.Body == nil {
			return []string{fmt.Sprintf("Не найдена функция `%s`.", fnName)}
		}
		found := false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if found || n == nil {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := call.Fun.(*ast.Ident); ok && id.Name == fnName {
				found = true
				return false
			}
			return true
		})
		if !found {
			return []string{fmt.Sprintf("Функция `%s` должна вызывать саму себя (рекурсия).", fnName)}
		}
		return nil
	}
}

func checkCommaOK(msg string) checkFn {
	return func(c *checkCtx) []string {
		found := false
		ast.Inspect(c.file, func(n ast.Node) bool {
			if found || n == nil {
				return false
			}
			as, ok := n.(*ast.AssignStmt)
			if !ok || len(as.Lhs) != 2 || len(as.Rhs) != 1 {
				return true
			}
			if _, ok := as.Rhs[0].(*ast.IndexExpr); ok {
				found = true
				return false
			}
			return true
		})
		if !found {
			return []string{msg}
		}
		return nil
	}
}

func checkMapType(typ, msg string) checkFn {
	return func(c *checkCtx) []string {
		found := false
		ast.Inspect(c.file, func(n ast.Node) bool {
			if found || n == nil {
				return false
			}
			if _, ok := n.(*ast.MapType); ok && typesEqual(exprText(n.(ast.Expr)), typ) {
				found = true
				return false
			}
			return true
		})
		if !found {
			return []string{msg}
		}
		return nil
	}
}

func checkFormatW(msg string) checkFn {
	return func(c *checkCtx) []string {
		found := false
		ast.Inspect(c.file, func(n ast.Node) bool {
			if found || n == nil {
				return false
			}
			lit, ok := n.(*ast.BasicLit)
			if ok && lit.Kind == token.STRING && strings.Contains(lit.Value, "%w") {
				found = true
				return false
			}
			return true
		})
		if !found {
			return []string{msg}
		}
		return nil
	}
}
