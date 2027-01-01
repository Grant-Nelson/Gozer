package ir

import (
	"go/token"
	"go/types"
)

// SelectorExpr is a node that represents an expression followed by a selector.
type SelectorExpr struct {
	// X is the expression being selected from.
	X Expr

	// Sel is the field selector name.
	Sel string

	// SelPos is the position of the selector name.
	SelPos token.Pos

	// SelType is the type of the selected field.
	SelType types.Type
}

var (
	_ Expr   = (*SelectorExpr)(nil)
	_ Stmt   = (*SelectorExpr)(nil)
	_ Parent = (*SelectorExpr)(nil)
)

func (*SelectorExpr) ExprNode() {}
func (*SelectorExpr) StmtNode() {}

func (n *SelectorExpr) Pos() token.Pos   { return n.SelPos }
func (n *SelectorExpr) Type() types.Type { return n.SelType }
func (n *SelectorExpr) String() string   { return `(` + n.X.String() + `).` + n.Sel }
func (n *SelectorExpr) ChildCount() int  { return 1 }

func (n *SelectorExpr) Children(yield ChildYield) {
	_ = YieldNode(&n.X, yield)
}

func (n *SelectorExpr) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.X = c.Clone(n.X)
	return n2
}
