package ir

import (
	"go/token"
	"go/types"
)

// PhiExpr is a node that represents a SSA Phi expression.
//
// See: https://en.wikipedia.org/wiki/Static_single-assignment_form
type PhiExpr struct {
	// Hint is optional information to help when debugging.
	Hint string

	// PhiPos is the position of the phi.
	PhiPos token.Pos

	// Block is the pointer to the block this phi is part of.
	Block *Block

	// Values are the values corresponding to the prior blocks
	// of the parent block this phi is part of.
	Values []Expr

	// ResultType is the type resulting from this phi expression.
	ResultType types.Type
}

var (
	_ Expr   = (*PhiExpr)(nil)
	_ Stmt   = (*PhiExpr)(nil)
	_ Parent = (*PhiExpr)(nil)
)

func (*PhiExpr) ExprNode() {}
func (*PhiExpr) StmtNode() {}

func (n *PhiExpr) Pos() token.Pos   { return n.PhiPos }
func (n *PhiExpr) Type() types.Type { return n.ResultType }
func (n *PhiExpr) String() string   { return `Φ{` + csvString(n.Values) + `}` }

func (n *PhiExpr) ChildCount() int { return len(n.Values) }
func (n *PhiExpr) Children(yield ChildYield) {
	_ = YieldSlice(&n.Values, yield)
}

func (n *PhiExpr) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Block = c.Copy(n.Block)
	n2.Values = c.CloneSlice(n.Values)
	return n2
}
