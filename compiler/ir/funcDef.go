package ir

import (
	"go/token"
	"go/types"
	"slices"
	"strings"

	"github.com/Grant-Nelson/Gozer/avail/predicate"
)

// FuncDef represents a named function declaration.
type FuncDef struct {
	// Comment for this function declaration.
	Comment string

	// Directives attached to this function declaration.
	Directives []Directive

	// FuncObj is the object with the type information for the function.
	FuncObj *types.Func

	// FuncPos is the position of `func` keyword for the function, method,
	// or function literal.
	FuncPos token.Pos

	// Signature is the type for the signature of the function.
	Signature *types.Signature

	// Blocks is the collection of statement blocks for this function.
	// The first block, `Blocks[0]`, in this slice is the entry point
	// for this function. If there are no blocks then this function
	// is a stub.
	Blocks []*Block

	// Nest is the parent function that this function is nested inside
	// or nil if top level function that is not nested.
	// Parent is not walked as a child of this reference.
	Nest *FuncDef

	// AnonFuncs is the anonymous functions nested inside this function.
	AnonFuncs []*FuncDef
}

var (
	_ Def    = (*FuncDef)(nil)
	_ Stmt   = (*FuncDef)(nil)
	_ Parent = (*FuncDef)(nil)
)

func (*FuncDef) DefNode()  {}
func (*FuncDef) StmtNode() {}

func (fn *FuncDef) Pos() token.Pos       { return fn.FuncPos }
func (fn *FuncDef) Type() types.Type     { return fn.Signature }
func (fn *FuncDef) Object() types.Object { return fn.FuncObj }
func (fn *FuncDef) Name() string         { return fn.FuncObj.Name() }
func (fn *FuncDef) FullName() string     { return fn.FuncObj.FullName() }

func (fn *FuncDef) Ref(refPos token.Pos) *FuncRef {
	return &FuncRef{
		RefPos: refPos,
		Def:    fn,
		// TypeArgs and Instance are not set here
	}
}

func (fn *FuncDef) String() string {
	buf := &strings.Builder{}
	buf.WriteString(trimComment(fn.Comment))
	buf.WriteString(directiveLinesString(fn.Directives))

	if fn.FuncObj != nil {
		buf.WriteString(`func `)
		buf.WriteString(fn.FuncObj.FullName())
		buf.WriteString(` `)
		sig := fn.FuncObj.Signature().String()
		sig, _ = strings.CutPrefix(sig, `func`)
		buf.WriteString(sig)
	} else {
		buf.WriteString(`<missing func object>`)
	}

	if len(fn.Blocks)+len(fn.AnonFuncs) <= 0 {
		buf.WriteString(` { }`)
		return buf.String()
	}

	buf.WriteString(` {`)

	for _, block := range fn.Blocks {
		buf.WriteString(nlStr)
		buf.WriteString(indentStr)
		buf.WriteString(indentInner(toString(block)))
	}

	for _, anon := range fn.AnonFuncs {
		buf.WriteString(nlStr)
		buf.WriteString(indentStr)
		buf.WriteString(indentInner(toString(anon)))
	}

	buf.WriteString(nlStr)
	buf.WriteString(`}`)
	return buf.String()
}

func (fn *FuncDef) ChildCount() int { return 1 + len(fn.Directives) + len(fn.AnonFuncs) }
func (fn *FuncDef) Children(yield ChildYield) {
	_ = YieldSlice(&fn.Directives, yield) &&
		YieldSlice(&fn.Blocks, yield) &&
		YieldSlice(&fn.AnonFuncs, yield)
}

func (fn *FuncDef) Clone(c *Cloner) Node {
	fn2 := c.ShallowCopy(fn)
	fn2.Directives = c.CloneSlice(fn.Directives)
	fn2.Blocks = c.CloneSlice(fn.Blocks)
	fn2.Nest = c.Copy(fn.Nest)
	fn2.AnonFuncs = c.CloneSlice(fn.AnonFuncs)
	return fn2
}

// Stub indicates this function is only a function stub defined without a function body.
func (fn *FuncDef) Stub() bool { return len(fn.Blocks) <= 0 }

// NewBlock creates a new empty block and adds it to this function.
func (fn *FuncDef) NewBlock(hint string, body []Stmt, params []*LocalDef) *Block {
	b := &Block{
		Index:  len(fn.Blocks),
		Hint:   hint,
		Body:   body,
		Params: params,
	}
	fn.Blocks = append(fn.Blocks, b)
	return b
}

func (fn *FuncDef) Remove(blk *Block) bool {
	index := slices.IndexFunc(fn.Blocks, predicate.Equal(blk))
	if index < 0 {
		return false
	}
	fn.Blocks = slices.Delete(fn.Blocks, index, index+1)
	for i := index; i < len(fn.Blocks); i++ {
		fn.Blocks[i].Index = i
	}
	return true
}
