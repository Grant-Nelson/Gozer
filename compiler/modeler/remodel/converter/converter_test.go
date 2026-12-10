package converter

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"

	"github.com/Grant-Nelson/Gozer/avail/astTools"
	"github.com/Grant-Nelson/Gozer/compiler/project"
)

func lines(lines ...string) string { return strings.Join(lines, "\n") }

func checkFile(t *testing.T, input, expected string) {
	t.Helper()

	ps, err := astTools.ParsePackage(map[string]string{`t.go`: input}, nil)
	if err != nil {
		t.Errorf(`Failed to parse package: %v`, err)
		return
	}

	mode := ssa.SanityCheckFunctions
	prog, sps := ssautil.Packages([]*packages.Package{ps}, mode)
	prog.Build()
	sp := sps[0]

	cr := New(nil)
	pp := &project.Package{
		Ast: ps,
		Ssa: sp,
	}
	_, err = cr.Remodel(pp)
	if err != nil {
		t.Errorf(`Failed to convert package: %v`, err)
		return
	}

	result := pp.Ir.String()
	result = strings.ReplaceAll(result, `command-line-arguments.`, `$.`)
	exp := slices.Collect(strings.Lines(expected))
	got := slices.Collect(strings.Lines(result))
	if diff := cmp.Diff(exp, got); len(diff) > 0 {
		t.Errorf("Unexpected results:\n%s", diff)
	}
}

func TestConverter_EmptyFunc(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo() {}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo () {`,
		`      block 0 ()<entry> {`,
		`        return`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_CondFunc(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo(cond bool, a, b int) int {`,
		`	x := a`,
		`	if cond {`,
		`		x = b`,
		`	}`,
		`	return x + 1`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo (cond bool, a int, b int) int {`,
		`      block 0 (cond bool, a int, b int)<entry> {`,
		`        if (ref var cond bool) {`, // TODO: Should simplify to a Ternary
		`          goto(block 1)`,
		`        } else {`,
		`          goto(block 2)`,
		`        }`,
		`      }`,
		`      block 1 ()<if.then> {`,
		`        goto(block 2)`,
		`      }`,
		`      block 2 ()<if.done> {`,
		`        def var t0 int = Φ{0: ref var a int, 1: ref var b int}`,
		`        return (ref var t0 int) + 1`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_SimpleFunc(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo(a, b int) int {`,
		`	return a + b`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo (a int, b int) int {`,
		`      block 0 (a int, b int)<entry> {`,
		`        return (ref var a int) + (ref var b int)`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_MathFunc(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo(x, y float64) float64 {`,
		`	return x*x + y*y`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo (x float64, y float64) float64 {`,
		`      block 0 (x float64, y float64)<entry> {`,
		`        return ((ref var x float64) * (ref var x float64)) + ((ref var y float64) * (ref var y float64))`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_FuncConstant(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo(a int) int {`,
		`	const b = 10`,
		`	return a + b`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo (a int) int {`,
		`      block 0 (a int)<entry> {`,
		`        return (ref var a int) + 10`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_OpFunc(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func scale(a, b int) int {`,
		`	return a * b`,
		`}`,
		``,
		`func foo(a, b int) int {`,
		`	x := 3*scale(a, 2) + b`,
		`	return x`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo (a int, b int) int {`,
		`      block 0 (a int, b int)<entry> {`,
		`        def var t0 int = $.scale(ref var a int, 2)`,
		`        return (3 * (ref var t0 int)) + (ref var b int)`,
		`      }`,
		`    }`,
		`    func $.scale (a int, b int) int {`,
		`      block 0 (a int, b int)<entry> {`,
		`        return (ref var a int) * (ref var b int)`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_ForLoop(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo(a, b int) int {`,
		`	var sum = 0`,
		`	for i := 0; i < b; i++ {`,
		`		sum += a`,
		`	}`,
		`	return sum`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo (a int, b int) int {`,
		`      block 0 (a int, b int)<entry> {`,
		`        goto(block 1)`,
		`      }`,
		`      block 1 ()<for.loop> {`,
		`        def var t0 int = Φ{0: 0, 2: (ref var t0 int) + (ref var a int)}`,
		`        def var t1 int = Φ{0: 0, 2: (ref var t1 int) + 1}`,
		`        if ((ref var t1 int) < (ref var b int)) {`,
		`          goto(block 2)`,
		`        } else {`,
		`          goto(block 3)`,
		`        }`,
		`      }`,
		`      block 2 ()<for.body> {`,
		`        goto(block 1)`, // TODO: Can be merged
		`      }`,
		`      block 3 ()<for.done> {`,
		`        return ref var t0 int`, // TODO: Can be merged
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_ForRange(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo(a, b int) int {`,
		`	var sum = 0`,
		`	for i := range b {`,
		`		_ = i`,
		`		sum += a`,
		`	}`,
		`	return sum`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo (a int, b int) int {`,
		`      block 0 (a int, b int)<entry> {`,
		`        if (0 < (ref var b int)) {`,
		`          goto(block 1)`,
		`        } else {`,
		`          goto(block 2)`,
		`        }`,
		`      }`,
		`      block 1 ()<rangeint.body> {`,
		`        def var t1 int = Φ{0: 0, 1: ref var t3 int}`,
		`        def var t2 int = Φ{0: 0, 1: ref var t4 int}`,
		`        def var t3 int = (ref var t1 int) + (ref var a int)`,
		`        def var t4 int = (ref var t2 int) + 1`,
		`        if ((ref var t4 int) < (ref var b int)) {`,
		`          goto(block 1)`,
		`        } else {`,
		`          goto(block 2)`,
		`        }`,
		`      }`,
		`      block 2 ()<rangeint.done> {`,
		`        def var t6 int = Φ{0: 0, 1: ref var t3 int}`,
		`        return ref var t6 int`, // TODO: Can be split
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_IfElse(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo(a, b int) int {`,
		`	if a > 4 {`,
		`		return 4`,
		`	} else if b > 4 {`,
		`		return -4`,
		`	} else {`,
		`		return a + b`,
		`	}`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo (a int, b int) int {`,
		`      block 0 (a int, b int)<entry> {`,
		`        if ((ref var a int) > 4) {`,
		`          goto(block 1)`,
		`        } else {`,
		`          goto(block 2)`,
		`        }`,
		`      }`,
		`      block 1 ()<if.then> {`,
		`        return 4`, // TODO: Can be merged
		`      }`,
		`      block 2 ()<if.else> {`,
		`        if ((ref var b int) > 4) {`, // TODO: Can be merged
		`          goto(block 3)`,
		`        } else {`,
		`          goto(block 4)`,
		`        }`,
		`      }`,
		`      block 3 ()<if.then> {`,
		`        return -4`, // TODO: Can be merged
		`      }`,
		`      block 4 ()<if.else> {`,
		`        return (ref var a int) + (ref var b int)`, // TODO: Can be merged
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_SimpleStructAndMethod(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`type Person struct{`,
		`	Name string`,
		`	Age  int`,
		`}`,
		``,
		`func (p *Person) String() string {`,
		`	return p.Name`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Types:`,
		`    type $.Person struct{Name string; Age int}`,
		`      func (*$.Person).String () string {`,
		`        block 0 (p *$.Person)<entry> {`,
		`          return p.Name`, // TODO: fix
		`        }`,
		`      }`,
		`}`,
	))
}

func TestConverter_Globals(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`// start is the initial value`,
		`const start = 0`,
		``,
		`// current is the current value`,
		`var current = start`,
		``,
		`// step is the stride of the value`,
		`const step = 1`,
		``,
		`// update adds step to current`,
		`var update = func() {`,
		`	current += step`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Consts:`,
		`    # start is the initial value`,
		`    const $.start untyped int = 0`,
		`    # step is the stride of the value`,
		`    const $.step untyped int = 1`,
		`  Vars:`,
		`    # current is the current value`,
		`    def var $.current int`,
		`    # update adds step to current`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_AtomicFunc(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`// foo is an atomic function.`,
		`//`,
		`//gozer:atomic`,
		`func foo() {}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    # foo is an atomic function.`,
		`    func $.foo () <atomic> {`,
		`      block 0 ()<entry> {`,
		`        return`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_BuildInFunc(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo() {`,
		`  println("Hello World")`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo () {`,
		`      block 0 ()<entry> {`,
		`        (builtin println)("Hello World")`,
		`        return`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_FmtImport(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`import "fmt"`,
		``,
		`func foo() {`,
		`	fmt.Println("Hello World")`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_Ellipse(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo(vs ...int) int {`,
		`	sum := 0`,
		`   for _, v := range vs {`,
		`		sum += v`,
		`	}`,
		`	return sum`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_Params(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo(a, b int) bool {`,
		`	return !(a*(b+1) > 10)`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo (a int, b int) bool {`,
		`      block 0 (a int, b int)<entry> {`,
		`        return !(((ref var a int) * ((ref var b int) + 1)) > 10)`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_SliceLit(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo(a, b int) []int {`,
		`	v := []int { a, a+1, b }`,
		`   return append([]int{}, v...)`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_SliceIndex(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func last(v []int) int {`,
		`	if count := len(v); count > 0 {`,
		`		return v[count-1]`,
		`	}`,
		`   return 0`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_MapIndex(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func has(m map[string]int, k string) bool {`,
		`	_, ok := m[k]`,
		`   return ok`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.has (m map[string]int, k string) bool {`,
		`      block 0 (m map[string]int, k string)<entry> {`,
		`        def var t0 (int, bool) = (ref var m map[string]int)[ref var k string]`,
		`        def var t1 int = (ref var t0 (int, bool))[0]`,  // TODO: REMOVE
		`        def var t2 bool = (ref var t0 (int, bool))[1]`, // TODO: Merge into return
		`        return ref var t2 bool`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_StringIndex(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func last(v string) byte {`,
		`	if count := len(v); count > 0 {`,
		`		return v[count-1]`,
		`	}`,
		`   return 0`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_GenericSliceIndex(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func last[V any, S ~[]V](s S) V {`,
		`	if count := len(s); count > 0 {`,
		`		return s[count-1]`,
		`	}`,
		`	var zero V`,
		`   return zero`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_GenericMapIndex(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func has[K comparable, V any, M ~map[K]V](m M, k K) bool {`,
		`	_, ok := m[k]`,
		`   return ok`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_GotoLabel(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo() {`,
		`	print("start")`,
		`	goto End`,
		`	print("unreachable")`,
		`	End:`,
		`   print("done")`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo () {`,
		`      block 0 ()<entry> {`,
		// TODO: Remove unused empty def but not call with side effect.
		`        builtin print(\"start\")`,
		`        builtin print(\"done\")`,
		`        return`,
		`      }`,
		`    }`,
		`}`,
	))
}

func TestConverter_Branch(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo() {`,
		`	for i := 0; i < 10; i++ {`,
		`		if i % 2 == 0 {`,
		`			println("even")`,
		`			continue`,
		`		}`,
		`		println("odd")`,
		`		break`,
		`	}`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_LabelBranch(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo() {`,
		`	Loop: for i := 0; i < 10; i++ {`,
		`		if i % 2 == 0 {`,
		`			println("even")`,
		`			continue Loop`,
		`		}`,
		`		println("odd")`,
		`		break Loop`,
		`	}`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_SimpleCall(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo() {`,
		`	bar()`,
		`}`,
		``,
		`func bar() {`,
		`	println("Boop")`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_GoFunc(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo() {`,
		`	go bar()`,
		`}`,
		``,
		`func bar() {`,
		`	println("Boop")`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_GenericCall(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo() {`,
		`	bar[int](42)`,
		`	bar("Hello")`,
		`}`,
		``,
		`func bar[T any](t T) {`,
		`	print(">", t, "<\n")`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_MultiGenericCall(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`func foo() {`,
		`	m := map[string]int{`,
		`		"banana": 6,`,
		`		"cat":    3,`,
		`	}`,
		`	bar[string, int](m)`,
		`}`,
		``,
		`func bar[K comparable, V any, M ~map[K]V](t M) {`,
		`	print(">", t, "<\n")`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_Struct(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`type Foo struct { name string }`,
		``,
		`func (f *Foo) String() string { return f.name }`,
		``,
		`func main() {`,
		`	f1 := &Foo{name: "Bob"}`,
		`	println(f1.String())`,
		``,
		`	f2 := &Foo{"Bob"}`,
		`   println(f1 == f2)`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}

func TestConverter_RecursiveLocalFunc(t *testing.T) {
	checkFile(t, lines(
		`package t`,
		``,
		`import "errors"`,
		``,
		`func main() {`,
		`	var fn func(string, int) (string, error)`,
		``,
		`	fn = func(phrase string, count int) (string, error) {`,
		`		if count <= 0 {`,
		`			return "", errors.New("invalid count")`,
		`		}`,
		`		if count == 1 {`,
		`			return phrase, nil`,
		`		}`,
		`		result, err := fn(phrase, count-1)`,
		`		if err != nil {`,
		`			return "", err`,
		`		}`,
		`		return phrase + " " + result, nil`,
		`	}`,
		``,
		`	println(fn("buffalo", 5))`,
		`}`,
	), lines(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	))
}
