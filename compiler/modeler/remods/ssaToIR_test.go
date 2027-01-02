package remods_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"

	"github.com/Grant-Nelson/Gozer/avail/astTools"
	"github.com/Grant-Nelson/Gozer/compiler/modeler/remods"
	"github.com/Grant-Nelson/Gozer/compiler/modeler/remods/blockMerger"
	"github.com/Grant-Nelson/Gozer/compiler/modeler/remods/converter"
	"github.com/Grant-Nelson/Gozer/compiler/modeler/remods/inEmbedder"
	"github.com/Grant-Nelson/Gozer/compiler/project"
)

func lines(lines ...string) string { return strings.Join(lines, "\n") }

type ssaToIrChecker struct {
	t   *testing.T
	pkg *project.Package

	disableEmbedding    bool
	disableBlockMerging bool
}

func checkFile(t *testing.T, input ...string) *ssaToIrChecker {
	return checkFiles(t, map[string]string{`t.go`: lines(input...)}, nil)
}

func checkFiles(t *testing.T, inputFiles map[string]string, extraFiles map[string]string) *ssaToIrChecker {
	t.Helper()
	ps, err := astTools.ParsePackage(inputFiles, extraFiles)
	if err != nil {
		t.Fatalf(`Failed to parse package: %v`, err)
	}

	mode := ssa.SanityCheckFunctions
	prog, sps := ssautil.Packages([]*packages.Package{ps}, mode)
	prog.Build()
	return &ssaToIrChecker{
		t: t,
		pkg: &project.Package{
			Ast: ps,
			Ssa: sps[0],
		},
	}
}

func (c *ssaToIrChecker) remodel() *ssaToIrChecker {
	c.t.Helper()
	g := remods.Group{
		converter.New(nil),
	}
	if !c.disableEmbedding {
		g = append(g, inEmbedder.New(nil))
	}
	if !c.disableBlockMerging {
		g = append(g, blockMerger.New(nil))
	}
	// TODO: Add more remodelers here
	_, err := g.Remodel(c.pkg)
	if err != nil {
		c.t.Fatalf(`Failed to convert package: %v`, err)
	}
	return c
}

func (c *ssaToIrChecker) irCheck(expected ...string) *ssaToIrChecker {
	c.t.Helper()
	result := c.pkg.Ir.String()
	result = strings.ReplaceAll(result, `command-line-arguments.`, `$.`)
	exp := slices.Collect(strings.Lines(lines(expected...)))
	got := slices.Collect(strings.Lines(result))
	if diff := cmp.Diff(exp, got); len(diff) > 0 {
		c.t.Errorf("Unexpected results:\n%s", diff)
	}
	return c
}

func (c *ssaToIrChecker) irCheckFunc(fnName string, expected ...string) *ssaToIrChecker {
	c.t.Helper()
	fnName = strings.ReplaceAll(fnName, `$.`, `command-line-arguments.`)
	fnDef := c.pkg.Ir.FindFunc(fnName)
	if fnDef == nil {
		c.t.Fatalf(`failed to find function named %q`, fnName)
	}
	result := fnDef.String()
	result = strings.ReplaceAll(result, `command-line-arguments.`, `$.`)
	exp := slices.Collect(strings.Lines(lines(expected...)))
	got := slices.Collect(strings.Lines(result))
	if diff := cmp.Diff(exp, got); len(diff) > 0 {
		c.t.Errorf("Unexpected results:\n%s", diff)
	}
	return c
}

func (c *ssaToIrChecker) irCheckType(typeName string, expected ...string) *ssaToIrChecker {
	c.t.Helper()
	typeName = strings.ReplaceAll(typeName, `$.`, `command-line-arguments.`)
	typeDef := c.pkg.Ir.FindType(typeName)
	if typeDef == nil {
		c.t.Fatalf(`failed to find type named %q`, typeName)
	}
	result := typeDef.String()
	result = strings.ReplaceAll(result, `command-line-arguments.`, `$.`)
	exp := slices.Collect(strings.Lines(lines(expected...)))
	got := slices.Collect(strings.Lines(result))
	if diff := cmp.Diff(exp, got); len(diff) > 0 {
		c.t.Errorf("Unexpected results:\n%s", diff)
	}
	return c
}

func TestConverter_EmptyFunc_NoBlockMerger(t *testing.T) {
	c := checkFile(t,
		`package t`,
		``,
		`func foo() {}`,
	)
	c.disableEmbedding = true
	c.disableBlockMerging = true
	c.remodel().irCheck(
		`package{`,
		`  Name: t`,
		`  Vars:`,
		`    init$guard bool`,
		`  Funcs:`,
		`    func $.foo () {`,
		`      block 0 ()<entry> {`,
		`        return`,
		`      }`,
		`    }`,
		`    func $.init () {`,
		`      block 0 ()<entry> {`,
		`        readonly var t0 bool = *(global ref init$guard *bool)`,
		`        if (ref var t0 bool) {`,
		`          goto 2`,
		`        } else {`,
		`          goto 1`,
		`        }`,
		`      }`,
		`      block 1 ()<init.start> {`,
		`        (*(global ref init$guard *bool)) = true`,
		`        goto 2`,
		`      }`,
		`      block 2 ()<init.done> {`,
		`        return`,
		`      }`,
		`    }`,
		`}`,
	)
}

func TestConverter_EmptyFunc(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo() {}`,
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		`  Vars:`,
		`    init$guard bool`,
		`  Funcs:`,
		`    func $.foo () {`,
		`      block 0 ()<entry> {`,
		`        return`,
		`      }`,
		`    }`,
		`    func $.init () {`,
		`      block 0 ()<entry> {`,
		`        if (*(global ref init$guard *bool)) {`,
		`          return`,
		`        } else {`,
		`          (*(global ref init$guard *bool)) = true`,
		`          return`,
		`        }`,
		`      }`,
		`    }`,
		`}`,
	)
}

func TestConverter_CondFunc(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(cond bool, a, b int) int {`,
		`	x := a`,
		`	if cond {`,
		`		x = b`,
		`	}`,
		`	return x`,
		`}`,
	).remodel().irCheckFunc(`foo`,
		`func $.foo (cond bool, a int, b int) int {`,
		`  block 0 (cond bool, a int, b int)<entry> {`,
		`    if (ref var cond bool) {`,
		`      return ref var b int`,
		`    } else {`,
		`      return ref var a int`,
		`    }`,
		`  }`,
		`}`,
	)
}

func TestConverter_CondFuncWithOp_NoEmbedding(t *testing.T) {
	c := checkFile(t,
		`package t`,
		``,
		`func foo(cond bool, a, b int) int {`,
		`	x := a`,
		`	if cond {`,
		`		x = b`,
		`	}`,
		`	return x + 1`,
		`}`,
	)
	c.disableEmbedding = true
	c.remodel().irCheckFunc(`foo`,
		`func $.foo (cond bool, a int, b int) int {`,
		`  block 0 (cond bool, a int, b int)<entry> {`,
		`    if (ref var cond bool) {`,
		`      goto 1`,
		`    } else {`,
		`      goto 1`,
		`    }`,
		`  }`,
		`  block 1 ()<if.done> {`,
		`    readonly var t0 int = Φ{ref var a int, ref var b int}`,
		`    readonly var t1 int = (ref var t0 int) + 1`,
		`    return ref var t1 int`,
		`  }`,
		`}`,
	)
}

func TestConverter_CondFuncWithOp_NoMerging(t *testing.T) {
	c := checkFile(t,
		`package t`,
		``,
		`func foo(cond bool, a, b int) int {`,
		`	x := a`,
		`	if cond {`,
		`		x = b`,
		`	}`,
		`	return x + 1`,
		`}`,
	)
	c.disableBlockMerging = true
	c.remodel().irCheckFunc(`foo`,
		`func $.foo (cond bool, a int, b int) int {`,
		`  block 0 (cond bool, a int, b int)<entry> {`,
		`    if (ref var cond bool) {`,
		`      goto 1`,
		`    } else {`,
		`      goto 2`,
		`    }`,
		`  }`,
		`  block 1 ()<if.then> {`,
		`    goto 2`,
		`  }`,
		`  block 2 ()<if.done> {`,
		`    readonly var t0 int = Φ{ref var a int, ref var b int}`,
		`    return (ref var t0 int) + 1`,
		`  }`,
		`}`,
	)
}

func TestConverter_CondFuncWithOp(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(cond bool, a, b int) int {`,
		`	x := a`,
		`	if cond {`,
		`		x = b`,
		`	}`,
		`	return x + 1`,
		`}`,
	).remodel().irCheckFunc(`foo`,
		`func $.foo (cond bool, a int, b int) int {`,
		`  block 0 (cond bool, a int, b int)<entry> {`,
		`    if (ref var cond bool) {`,
		`      return (ref var b int) + 1`,
		`    } else {`,
		`      return (ref var a int) + 1`,
		`    }`,
		`  }`,
		`}`,
	)
}

func TestConverter_CondFuncWithTuple(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(cond bool, a, b int) (int, int) {`,
		`	x, y := a, b`,
		`	if cond {`,
		`		x = b`,
		`       y = a`,
		`	}`,
		`	return x, y`,
		`}`,
	).remodel().irCheckFunc(`foo`,
		`func $.foo (cond bool, a int, b int) (int, int) {`,
		`  block 0 (cond bool, a int, b int)<entry> {`,
		`    if (ref var cond bool) {`,
		`      return ref var b int, ref var a int`,
		`    } else {`,
		`      return ref var a int, ref var b int`,
		`    }`,
		`  }`,
		`}`,
	)
}

func TestConverter_CondFuncWithTupleAndOps(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(cond bool, a, b int) (int, int) {`,
		`	x, y := a, b`,
		`	if cond {`,
		`		x = b << 3`,
		`       y = a + 5`,
		`	}`,
		`	return (x - 2) >> 3, y*2 + 1`,
		`}`,
	).remodel().irCheckFunc(`foo`,
		`func $.foo (cond bool, a int, b int) (int, int) {`,
		`  block 0 (cond bool, a int, b int)<entry> {`,
		`    if (ref var cond bool) {`,
		`      return (((ref var b int) << 3) - 2) >> 3, (((ref var a int) + 5) * 2) + 1`,
		`    } else {`,
		`      return ((ref var a int) - 2) >> 3, ((ref var b int) * 2) + 1`,
		`    }`,
		`  }`,
		`}`,
	)
}

func TestConverter_SimpleFunc(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(a, b int) int {`,
		`	return a + b`,
		`}`,
	).remodel().irCheckFunc(`foo`,
		`func $.foo (a int, b int) int {`,
		`  block 0 (a int, b int)<entry> {`,
		`    return (ref var a int) + (ref var b int)`,
		`  }`,
		`}`,
	)
}

func TestConverter_MathFunc(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(x, y float64) float64 {`,
		`	return x*x + y*y`,
		`}`,
	).remodel().irCheckFunc(`foo`,
		`func $.foo (x float64, y float64) float64 {`,
		`  block 0 (x float64, y float64)<entry> {`,
		`    return ((ref var x float64) * (ref var x float64)) + ((ref var y float64) * (ref var y float64))`,
		`  }`,
		`}`,
	)
}

func TestConverter_FuncConstant(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(a int) int {`,
		`	const b = 10`,
		`	return a + b`,
		`}`,
	).remodel().irCheckFunc(`foo`,
		`func $.foo (a int) int {`,
		`  block 0 (a int)<entry> {`,
		`    return (ref var a int) + 10`,
		`  }`,
		`}`,
	)
}

func TestConverter_OpFunc(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheckFunc(`foo`,
		`func $.foo (a int, b int) int {`,
		`  block 0 (a int, b int)<entry> {`,
		`    readonly var t0 int = ($.scale)(ref var a int, 2)`,
		`    return (3 * (ref var t0 int)) + (ref var b int)`,
		`  }`,
		`}`,
	).irCheckFunc(`scale`,
		`func $.scale (a int, b int) int {`,
		`  block 0 (a int, b int)<entry> {`,
		`    return (ref var a int) * (ref var b int)`,
		`  }`,
		`}`,
	)
}

func TestConverter_ForLoop(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(a, b int) int {`,
		`	var sum = 0`,
		`	for i := 0; i < b; i++ {`,
		`		sum += a`,
		`	}`,
		`	return sum`,
		`}`,
	).remodel().irCheckFunc(`foo`,
		`func $.foo (a int, b int) int {`,
		`  block 0 (a int, b int)<entry> {`,
		`    goto 1`,
		`  }`,
		`  block 1 ()<for.loop> {`,
		`    readonly var t0 int = Φ{0, (ref var t0 int) + (ref var a int)}`,
		`    readonly var t1 int = Φ{0, (ref var t1 int) + 1}`,
		`    if ((ref var t1 int) < (ref var b int)) {`,
		`      goto 1`,
		`    } else {`,
		`      return ref var t0 int`,
		`    }`,
		`  }`,
		`}`,
	)
}

func TestConverter_ForRange(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheckFunc(`foo`,
		`func $.foo (a int, b int) int {`,
		`  block 0 (a int, b int)<entry> {`,
		`    if (0 < (ref var b int)) {`,
		`      goto 1`,
		`    } else {`,
		`      return 0`,
		`    }`,
		`  }`,
		`  block 1 ()<rangeint.body> {`,
		`    readonly var t1 int = Φ{0, ref var t3 int}`,
		`    readonly var t2 int = Φ{0, ref var t4 int}`,
		`    readonly var t3 int = (ref var t1 int) + (ref var a int)`,
		`    readonly var t4 int = (ref var t2 int) + 1`,
		`    if ((ref var t4 int) < (ref var b int)) {`,
		`      goto 1`,
		`    } else {`,
		`      return ref var t3 int`,
		`    }`,
		`  }`,
		`}`,
	)
}

func TestConverter_IfElse(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheckFunc(`foo`,
		`func $.foo (a int, b int) int {`,
		`  block 0 (a int, b int)<entry> {`,
		`    if ((ref var a int) > 4) {`,
		`      return 4`,
		`    } else if ((ref var b int) > 4) {`,
		`      return -4`,
		`    } else {`,
		`      return (ref var a int) + (ref var b int)`,
		`    }`,
		`  }`,
		`}`,
	)
}

func TestConverter_SimpleStructAndMethod(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheckType(`Person`,
		`type $.Person struct{Name string; Age int}`,
		`  func (*$.Person).String () string {`,
		`    block 0 (p *$.Person)<entry> {`,
		`      return *(ref var t0 *string)`, // TODO: Simplify deref
		`    }`,
		`  }`,
	)
}

func TestConverter_Globals(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		`  Consts:`,
		`    # start is the initial value`,
		`    const $.start untyped int = 0`,
		`    # step is the stride of the value`,
		`    const $.step untyped int = 1`,
		`  Vars:`,
		`    # current is the current value`,
		`    $.current int`,
		`    init$guard bool`,
		`    # update adds step to current`,
		`    $.update func()`,
		`  Funcs:`,
		`    func $.init () {`,
		`      block 0 ()<entry> {`,
		`        if (*(global ref init$guard *bool)) {`,
		`          return`,
		`        } else {`,
		`          (*(global ref init$guard *bool)) = true`,
		`          (*(global ref current *int)) = 0`,
		`          (*(global ref update *func())) = ($.init$1)`,
		`          return`,
		`        }`,
		`      }`,
		`      func $.init$1 () {`, // The function assigned to `update`
		`        block 0 ()<entry> {`,
		`          (*(global ref current *int)) = ((*(global ref current *int)) + 1)`,
		`          return`,
		`        }`,
		`      }`,
		`    }`,
		`}`,
	)
}

func TestConverter_AtomicFunc(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`// foo is an atomic function.`,
		`//`,
		`//gozer:atomic`,
		`func foo() {}`,
	).remodel().irCheckFunc(`foo`,
		`# foo is an atomic function.`,
		`@Atomic`,
		`func $.foo () {`,
		`  block 0 ()<entry> {`,
		`    return`,
		`  }`,
		`}`,
	)
}

func TestConverter_BuildInFunc(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo() {`,
		`  println("Hello World")`,
		`}`,
	).remodel().irCheckFunc(`foo`,
		`func $.foo () {`,
		`  block 0 ()<entry> {`,
		`    (builtin println)("Hello World")`,
		`    return`,
		`  }`,
		`}`,
	)
}

func TestConverter_FmtImport(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`import "fmt"`,
		``,
		`func foo() {`,
		`	fmt.Println("Hello World")`,
		`}`,
	).remodel().irCheckFunc(`foo`,
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_Ellipse(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(vs ...int) int {`,
		`	sum := 0`,
		`   for _, v := range vs {`,
		`		sum += v`,
		`	}`,
		`	return sum`,
		`}`,
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_Params(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(a, b int) bool {`,
		`	return !(a*(b+1) > 10)`,
		`}`,
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		`  Funcs:`,
		`    func $.foo (a int, b int) bool {`,
		`      block 0 (a int, b int)<entry> {`,
		`        return !(((ref var a int) * ((ref var b int) + 1)) > 10)`,
		`      }`,
		`    }`,
		`}`,
	)
}

func TestConverter_SliceLit(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo(a, b int) []int {`,
		`	v := []int { a, a+1, b }`,
		`   return append([]int{}, v...)`,
		`}`,
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_SliceIndex(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func last(v []int) int {`,
		`	if count := len(v); count > 0 {`,
		`		return v[count-1]`,
		`	}`,
		`   return 0`,
		`}`,
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_MapIndex(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func has(m map[string]int, k string) bool {`,
		`	_, ok := m[k]`,
		`   return ok`,
		`}`,
	).remodel().irCheck(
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
	)
}

func TestConverter_StringIndex(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func last(v string) byte {`,
		`	if count := len(v); count > 0 {`,
		`		return v[count-1]`,
		`	}`,
		`   return 0`,
		`}`,
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_GenericSliceIndex(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func last[V any, S ~[]V](s S) V {`,
		`	if count := len(s); count > 0 {`,
		`		return s[count-1]`,
		`	}`,
		`	var zero V`,
		`   return zero`,
		`}`,
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_GenericMapIndex(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func has[K comparable, V any, M ~map[K]V](m M, k K) bool {`,
		`	_, ok := m[k]`,
		`   return ok`,
		`}`,
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_GotoLabel(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo() {`,
		`	print("start")`,
		`	goto End`,
		`	print("unreachable")`,
		`	End:`,
		`   print("done")`,
		`}`,
	).remodel().irCheck(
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
	)
}

func TestConverter_Branch(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_LabelBranch(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_SimpleCall(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo() {`,
		`	bar()`,
		`}`,
		``,
		`func bar() {`,
		`	println("Boop")`,
		`}`,
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_GoFunc(t *testing.T) {
	checkFile(t,
		`package t`,
		``,
		`func foo() {`,
		`	go bar()`,
		`}`,
		``,
		`func bar() {`,
		`	println("Boop")`,
		`}`,
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_GenericCall(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_MultiGenericCall(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_Struct(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}

func TestConverter_RecursiveLocalFunc(t *testing.T) {
	checkFile(t,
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
	).remodel().irCheck(
		`package{`,
		`  Name: t`,
		// TODO: Finish
		`}`,
	)
}
