package ir

import (
	"go/token"
	"go/types"
)

// IndexExpr is a node that represents an expression followed by an index.
type IndexExpr struct {
	// X is the expression that is being indexed.
	X Expr

	// LeftPos is the position of the "["
	LeftPos token.Pos

	// Index is the expression for the index.
	Index Expr

	// ResultType is the type resulting from this index.
	ResultType types.Type
}

var (
	_ Expr   = (*IndexExpr)(nil)
	_ Stmt   = (*IndexExpr)(nil)
	_ Parent = (*IndexExpr)(nil)
)

func (*IndexExpr) ExprNode() {}
func (*IndexExpr) StmtNode() {}

func (n *IndexExpr) Pos() token.Pos   { return n.LeftPos }
func (n *IndexExpr) Type() types.Type { return n.ResultType }

func (n *IndexExpr) String() string {
	return paren(n.X) + `[` + toString(n.Index) + `]`
}

func (n *IndexExpr) ChildCount() int { return 2 }

func (n *IndexExpr) Children(yield ChildYield) {
	_ = YieldNode(&n.X, yield) &&
		YieldNode(&n.Index, yield)
}

func (n *IndexExpr) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.X = c.Clone(n.X)
	n2.Index = c.Clone(n.Index)
	return n2
}
