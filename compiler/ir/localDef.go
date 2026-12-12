package ir

import (
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// LocalDef is the declaration/definition for a single parameter,
// results, receiver, and free variable.
type LocalDef struct {
	// Comment for this variable.
	Comment string

	// Directives attached to this variable.
	Directives []Directive

	// VarObj is the object for this variable.
	VarObj *types.Var

	// Value is the optional initial assigned of the variable or
	// nil to initialize to zero or the variable is a parameter.
	Value Expr

	// Refs are all the references to this variable.
	// These are not walked as children of this reference.
	Refs []*LocalRef

	// Readonly means the variable is a single assignment.
	Readonly bool
}

var (
	_ Def    = (*LocalDef)(nil)
	_ Expr   = (*LocalDef)(nil)
	_ Stmt   = (*LocalDef)(nil)
	_ Parent = (*LocalDef)(nil)
	_ VarDef = (*LocalDef)(nil)
)

func (*LocalDef) ExprNode()   {}
func (*LocalDef) DefNode()    {}
func (*LocalDef) StmtNode()   {}
func (*LocalDef) VarDefNode() {}

func (n *LocalDef) Pos() token.Pos       { return n.VarObj.Pos() }
func (n *LocalDef) Type() types.Type     { return n.VarObj.Type() }
func (n *LocalDef) Object() types.Object { return n.VarObj }
func (n *LocalDef) Name() string         { return n.VarObj.Name() }
func (n *LocalDef) Kind() types.VarKind  { return n.VarObj.Kind() }
func (n *LocalDef) Blank() bool          { return n.Name() == `_` }
func (n *LocalDef) RefCount() int        { return len(n.Refs) }

func (n *LocalDef) Ref(refPos token.Pos) *LocalRef {
	// Do not assume the references are sorted.
	i := slices.IndexFunc(n.Refs, posMatch[*LocalRef](refPos))
	if i >= 0 {
		return n.Refs[i]
	}
	ref := &LocalRef{
		RefPos: refPos,
		Def:    n,
	}
	n.Refs = append(n.Refs, ref)
	slices.SortFunc(n.Refs, cmpPos)
	return ref
}

func (n *LocalDef) String() string {
	buf := &strings.Builder{}
	buf.WriteString(trimComment(n.Comment))
	if n.VarObj == nil {
		buf.WriteString(`<missing var obj>`)
	} else if n.Blank() {
		buf.WriteString(`_`)
	} else {
		result, _ := strings.CutPrefix(toString(n.VarObj), `var `)
		buf.WriteString(result)
	}
	if n.Value != nil {
		buf.WriteString(` = `)
		buf.WriteString(toString(n.Value))
	}
	return buf.String()
}

func (n *LocalDef) ChildCount() int { return 1 + len(n.Directives) }

func (n *LocalDef) Children(yield func(Node) bool) {
	_ = YieldSlice(n.Directives, yield) &&
		YieldNode(n.Value, yield)
}
