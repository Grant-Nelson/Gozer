package ir

import (
	"go/token"
	"go/types"
	"slices"
)

// ConstDef is the declaration/definition for a single constant.
type ConstDef struct {
	// Comment for this constant.
	Comment string

	// Directives attached to this constant.
	Directives []Directive

	// ConstObj is the object for this constant.
	ConstObj *types.Const

	// Refs are all the references to this constant.
	// These are not walked as children of this reference.
	Refs []*ConstRef
}

var (
	_ Def    = (*ConstDef)(nil)
	_ Expr   = (*ConstDef)(nil)
	_ Stmt   = (*ConstDef)(nil)
	_ Parent = (*ConstDef)(nil)
)

func (*ConstDef) DefNode()  {}
func (*ConstDef) ExprNode() {}
func (*ConstDef) StmtNode() {}
func (*ConstDef) RefNode()  {}

func (n *ConstDef) Pos() token.Pos       { return n.ConstObj.Pos() }
func (n *ConstDef) Type() types.Type     { return n.ConstObj.Type() }
func (n *ConstDef) Object() types.Object { return n.ConstObj }
func (n *ConstDef) RefCount() int        { return len(n.Refs) }

func (n *ConstDef) Ref(refPos token.Pos) *ConstRef {
	// Do not assume the references are sorted.
	i := slices.IndexFunc(n.Refs, posMatch[*ConstRef](refPos))
	if i >= 0 {
		return n.Refs[i]
	}
	ref := &ConstRef{
		RefPos: refPos,
		Def:    n,
	}
	n.Refs = append(n.Refs, ref)
	slices.SortFunc(n.Refs, cmpPos)
	return ref
}

func (n *ConstDef) String() string {
	return trimComment(n.Comment) + toString(n.ConstObj) + ` = ` + toString(n.ConstObj.Val())
}

func (n *ConstDef) ChildCount() int { return len(n.Directives) }
func (n *ConstDef) Children(yield func(Node) bool) {
	_ = YieldSlice(n.Directives, yield)
}
