package ir

import (
	"cmp"
	"fmt"
	"go/constant"
	"go/token"
	"regexp"
	"strings"
	"sync"

	"github.com/Grant-Nelson/Gozer/compiler/ir/enums/binaryOp"
	"github.com/Grant-Nelson/Gozer/compiler/ir/enums/unaryOp"
)

// Is determines if the given value is of the given type.
func Is[T any](v any) bool {
	_, ok := v.(T)
	return ok
}

const (
	indentStr = `  `
	nlStr     = "\n"
)

func toTrimmedPrefix(t any) string {
	e := toString(t)
	e, _ = strings.CutPrefix(e, `global `)
	e, _ = strings.CutPrefix(e, `def `)
	e, _ = strings.CutPrefix(e, `var `)
	return e
}

func csvString[E any, S ~[]E](s S) string {
	const sep = `, `
	elems := make([]string, len(s))
	for i, elem := range s {
		elems[i] = toTrimmedPrefix(elem)
	}
	return strings.Join(elems, sep)
}

func linesString[E any, S ~[]E](s S) string {
	elems := make([]string, len(s))
	for i, elem := range s {
		elems[i] = indentStr + indentInner(toTrimmedPrefix(elem))
	}
	return strings.Join(elems, nlStr)
}

func indentInner(s string) string {
	return strings.ReplaceAll(s, nlStr, nlStr+indentStr)
}

func bodyString[E any, S ~[]E](body S) string {
	if len(body) <= 0 {
		return ` {}`
	}
	return ` {` + nlStr + linesString(body) + nlStr + `}`
}

func groupString[E any, S ~[]E](name string, group S) string {
	if len(group) <= 0 {
		return ``
	}
	return indentStr + name + `:` + nlStr + indentStr +
		indentInner(linesString(group)) + nlStr
}

var wordReg = sync.OnceValue(func() *regexp.Regexp {
	return regexp.MustCompile(`^[a-zA-Z0-9_$.]+$`)
})

func paren(a Expr) string {
	v := `_`
	if a != nil {
		v = toString(a)
	}
	if wordReg().MatchString(v) {
		return v
	}
	return `(` + v + `)`
}

func emptyZeroOrString[T comparable](t T) string {
	var zero T
	if t == zero {
		return ``
	}
	return toString(t)
}

func toString(t any) string {
	switch t := t.(type) {
	case nil:
		return `<nil>`
	case string:
		return t
	case constant.Value:
		return t.ExactString()
	case interface{ String() string }:
		return t.String()
	default:
		return fmt.Sprintf(`%v`, t)
	}
}

func trimComment(c string) string {
	if len(c) <= 0 {
		return ``
	}
	const trim = 60
	if len(c) > trim {
		c = c[:trim-3] + `...`
	}
	return `# ` + c + "\n"
}

func CmpPos[T interface{ Pos() token.Pos }](a, b T) int {
	return cmp.Compare(a.Pos(), b.Pos())
}

func PosMatch[T interface{ Pos() token.Pos }](p token.Pos) func(a T) bool {
	return func(a T) bool { return p == a.Pos() }
}

func Replace[T0, T1 NodeConstraint, T2 Node](root T0, target T1, replacements ...T2) bool {
	for w := range Walk(root) {
		if w.Get() == target {
			rs := make([]Node, len(replacements))
			for i, r := range replacements {
				rs[i] = r
			}
			w.Set(rs...)
			return true
		}
	}
	return false
}

// PotentialSideEffectNode indicates if the given node may potentially
// cause a side effect meaning that the order it is called around other
// nodes with potential side effects is important. The order must
// match the source code's order so that the output occurs the same.
// Side effects include io, assignments (not definitions), and panics.
func PotentialSideEffectNode(n Node) bool {
	switch x := n.(type) {
	// TODO: Add indexing for out-of-bounds (not maps) and more.
	case nil:
		return false
	case *CallExpr:
		// Calls can contain side effects.
		return true
	case *BinaryExpr:
		// Divide by zeros may panic.
		return x.Op == binaryOp.Divide ||
			x.Op == binaryOp.DivideAssign
	case *SliceExpr:
		// Slicing can cause an out-of-bounds panic.
		return true
	case *UnaryExpr:
		// A dereference of a nil pointer will panic.
		return x.Op == unaryOp.Dereference
	case *TypeAssertExpr:
		// TODO: Should not return true if okay-tuple.
		return true
	default:
		return false
	}
}
