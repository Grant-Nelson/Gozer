package ir

import (
	"go/token"
	"go/types"

	"github.com/Grant-Nelson/Gozer/compiler/ir/enums/unaryOp"
)

// UnaryExpr is a node that represents a unary expression.
type UnaryExpr struct {
	// OpPos is the position of the operator.
	OpPos token.Pos

	// Op is the unary operator token (e.g. +, -, !, ^, &, <-).
	Op unaryOp.UnaryOp

	// X is the operand.
	X Expr

	// ResultType is the type resulting from this unary expression.
	ResultType types.Type
}

var (
	_ Expr   = (*UnaryExpr)(nil)
	_ Stmt   = (*UnaryExpr)(nil)
	_ Parent = (*UnaryExpr)(nil)
)

func (*UnaryExpr) ExprNode() {}
func (*UnaryExpr) StmtNode() {}

func (n *UnaryExpr) Pos() token.Pos   { return n.OpPos }
func (n *UnaryExpr) Type() types.Type { return n.ResultType }

func (n *UnaryExpr) String() string {
	switch n.Op {
	case unaryOp.Paren:
		if n.X != nil {
			return `⸨` + toString(n.X) + `⸩`
		}
		return `⸨_⸩`
	case unaryOp.PostInc, unaryOp.PostDec:
		return paren(n.X) + toString(n.Op)
	default:
		return toString(n.Op) + paren(n.X)
	}
}

func (n *UnaryExpr) ChildCount() int { return 1 }

func (n *UnaryExpr) Children(yield ChildYield) {
	_ = YieldNode(&n.X, yield)
}

func (n *UnaryExpr) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.X = c.Clone(n.X)
	return n2
}
