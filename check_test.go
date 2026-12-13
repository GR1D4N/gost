package main

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func probeCtx(t *testing.T, code string) *checkCtx {
	t.Helper()
	src, _ := ensurePackage(code)
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "solution.go", src, parser.ParseComments|parser.AllErrors)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	c := &checkCtx{src: src, fset: fset, file: file}
	c.info = typeInfo(fset, file)
	return c
}

func TestChecksFailClosedWhenTargetMissing(t *testing.T) {
	c := probeCtx(t, "package main\nfunc main(){}\n")
	cases := map[string][]string{
		"node":       checkNodesInFunc("Missing", []string{"if"}, "need if")(c),
		"methodCall": checkMethodCallInFunc("Missing", "mu", "Lock", "need lock")(c),
		"recursion":  checkRecursion("Missing")(c),
		"embedded":   checkEmbedded("Missing", "User")(c),
	}
	for name, errs := range cases {
		if len(errs) == 0 {
			t.Errorf("%s: проверка молча прошла при отсутствующей цели", name)
		}
	}
}

func TestCheckVarRequiresPackageLevel(t *testing.T) {
	local := probeCtx(t, "package main\nfunc main(){ count := 7; _ = count }\n")
	if errs := checkVar("count", "int", "7")(local); len(errs) == 0 {
		t.Error("локальная переменная не должна проходить пакетную проверку")
	}
	pkg := probeCtx(t, "package main\nvar count int = 7\nfunc main(){ _ = count }\n")
	if errs := checkVar("count", "int", "7")(pkg); len(errs) != 0 {
		t.Errorf("пакетная переменная отклонена: %v", errs)
	}
	// Та же ошибка не должна маскировать переменную внутри функции-литерала.
	lit := probeCtx(t, "package main\nvar f = func(){ var count int = 7; _ = count }\nfunc main(){ _ = f }\n")
	if errs := checkVar("count", "int", "7")(lit); len(errs) == 0 {
		t.Error("переменная внутри функции-литерала не должна проходить пакетную проверку")
	}
}

func TestCheckConstRequiresPackageLevel(t *testing.T) {
	local := probeCtx(t, "package main\nfunc main(){ const Limit = 3; _ = Limit }\n")
	if errs := checkConst("Limit", "3")(local); len(errs) == 0 {
		t.Error("локальная константа не должна проходить пакетную проверку")
	}
	pkg := probeCtx(t, "package main\nconst Limit = 3\nfunc main(){ _ = Limit }\n")
	if errs := checkConst("Limit", "3")(pkg); len(errs) != 0 {
		t.Errorf("пакетная константа отклонена: %v", errs)
	}
}

func TestCheckShortVarScope(t *testing.T) {
	direct := probeCtx(t, "package main\nfunc main(){ attempts := 126; _ = attempts }\n")
	if errs := checkShortVar("attempts", 126)(direct); len(errs) != 0 {
		t.Errorf("прямое объявление в main отклонено: %v", errs)
	}
	nestedBlock := probeCtx(t, "package main\nfunc main(){ if true { attempts := 126; _ = attempts } }\n")
	if errs := checkShortVar("attempts", 126)(nestedBlock); len(errs) != 0 {
		t.Errorf("объявление во вложенном блоке main отклонено: %v", errs)
	}
	innerFunc := probeCtx(t, "package main\nfunc main(){ f := func(){ attempts := 126; _ = attempts }; _ = f }\n")
	if errs := checkShortVar("attempts", 126)(innerFunc); len(errs) == 0 {
		t.Error("объявление внутри функции-литерала не должно проходить проверку")
	}
	otherFunc := probeCtx(t, "package main\nfunc other(){ attempts := 126; _ = attempts }\nfunc main(){}\n")
	if errs := checkShortVar("attempts", 126)(otherFunc); len(errs) == 0 {
		t.Error("объявление в другой функции не должно проходить проверку")
	}
}

func TestCheckVarExistsExplicitImportedType(t *testing.T) {
	c := probeCtx(t, "package main\nimport \"time\"\nvar D time.Duration = time.Second\nfunc main(){ _ = D }\n")
	if errs := checkVarExists("D", "time.Duration", "msg")(c); len(errs) != 0 {
		t.Errorf("явный импортированный тип отклонён: %v", errs)
	}
	if !strings.Contains(checkVarExists("Missing", "time.Duration", "нужна переменная D")(c)[0], "нужна переменная D") {
		t.Error("кастомное сообщение о пропущенной переменной потерялось")
	}
}

func TestCheckNodesAndCallsPositive(t *testing.T) {
	c := probeCtx(t, "package main\nimport \"fmt\"\nfunc F(n int) int { if n > 0 { fmt.Println(n) }; return n }\nfunc main(){}\n")
	if errs := checkNodesInFunc("F", []string{"if"}, "need if")(c); len(errs) != 0 {
		t.Errorf("node if не найден: %v", errs)
	}
	if errs := checkCall("fmt", "Println", "need print")(c); len(errs) != 0 {
		t.Errorf("call fmt.Println не найден: %v", errs)
	}
	if errs := checkNodesInFunc("F", []string{"for"}, "need for")(c); len(errs) == 0 {
		t.Error("node for не должен проходить при отсутствии цикла")
	}
}
