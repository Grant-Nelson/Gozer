package ir

import (
	"go/token"
	"go/types"
)

// TODO: See if there is a better way to store instantiations

// IndexListExpr is a node that represents an expression followed by a list of indices.
type IndexListExpr struct {
	// X is the expression that is being indexed.
	X Expr

	// LeftPos is the position of the "["
	LeftPos token.Pos

	// Indices is the expression for the indices.
	Indices []Expr

	// ResultType is the resulting type after this assert.
	ResultType types.Type
}

var (
	_ Expr   = (*IndexListExpr)(nil)
	_ Stmt   = (*IndexListExpr)(nil)
	_ Parent = (*IndexListExpr)(nil)
)

func (*IndexListExpr) ExprNode() {}
func (*IndexListExpr) StmtNode() {}

func (n *IndexListExpr) Pos() token.Pos   { return n.LeftPos }
func (n *IndexListExpr) Type() types.Type { return n.ResultType }

func (n *IndexListExpr) String() string {
	return toString(n.X) + `[` + csvString(n.Indices) + `]`
}

func (n *IndexListExpr) ChildCount() int { return 2 }

func (n *IndexListExpr) Children(yield ChildYield) {
	_ = YieldNode(&n.X, yield) &&
		YieldSlice(&n.Indices, yield)
}

func (n *IndexListExpr) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Indices = c.CloneSlice(n.Indices)
	return n2
}
