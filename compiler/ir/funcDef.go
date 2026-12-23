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

	// Atomic indicates that this function should NOT be broken up into
	// flow control blocks, meaning that the scheduler running in one real
	// thread environment should not swap goroutines.
	//
	// Atomic is based on the directive `//gozer:atomic` or `//go:nosplit`
	// However, the function may still not be atomic if it contains blocking
	// calls such as a send, receive, sleep, or lock. Calling a function
	// on an interface that is not pinned to a package could be blocking so
	// is treated as always blocking. That goes for calling a function on
	// a generic type as well.
	//
	// For a target language like typescript, calling a non-atomic function
	// from an atomic function will have a signature mismatch since the parameters
	// and returns from a non-atomic function will have parameters and returns
	// specifically designed for the schedular to call.
	Atomic bool

	// NoInline indicates the `//go:noinline` was attached to this function,
	// meaning that calls to the function should not be inlined, overriding
	// the usual optimization rules. This is typically only set via directive
	// for special runtime functions or when debugging the compiler.
	// Functions will be scanned to determine which ones can be inlined and
	// all others will set this to true to indicate that the function can not
	// be used inline.
	NoInline bool

	// NoRace indicates the `//go:norace` was attached to this function,
	// meaning that the function's memory accesses must be ignored by the race
	// detector. This is most commonly used in low-level code invoked at times
	// when it is unsafe to call into the race detector runtime.
	NoRace bool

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

	// Parent is the parent function to this function or
	// nil if not nested into another function.
	// Parent is not walked as a child of this reference.
	Parent *FuncDef

	// AnonFuncs is the anonymous functions inside this function.
	AnonFuncs []*FuncDef

	// Refs are all the references to this function.
	// If this function is generic then the reference may have the
	// type arguments for partial or full instantiation.
	// These are not walked as children of this reference.
	Refs []*FuncRef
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

	buf.WriteString(` `)
	if fn.Atomic {
		buf.WriteString(`<atomic> `)
	}
	if fn.NoInline {
		buf.WriteString(`<no inline> `)
	}
	if fn.NoRace {
		buf.WriteString(`<no race> `)
	}

	if len(fn.Blocks)+len(fn.AnonFuncs) <= 0 {
		buf.WriteString(`{ }`)
		return buf.String()
	}

	buf.WriteString(`{`)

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
