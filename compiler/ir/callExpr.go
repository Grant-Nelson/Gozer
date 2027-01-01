package ir

import (
	"go/token"
	"go/types"
)

// CallExpr is a node that represents a function or method call expression.
type CallExpr struct {
	// Fun is the function or method being called.
	Fun Expr

	// LeftParenPos is the position of the "(".
	LeftParenPos token.Pos

	// Args are the arguments to the call.
	Args []Expr

	// Expanded indicates if there is a "..." for the last variadic argument
	// to expand zero or more values.
	Expanded bool

	// ResultType is the type that is returned from this call.
	ResultType types.Type

	// FromBlock is the block this call is part of.
	FromBlock *Block

	// Follow is the block to goto after this call returns.
	Follow *Block
}

var (
	_ Expr     = (*CallExpr)(nil)
	_ Stmt     = (*CallExpr)(nil)
	_ FlowCtrl = (*CallExpr)(nil)
	_ Parent   = (*CallExpr)(nil)
)

func (*CallExpr) ExprNode()     {}
func (*CallExpr) StmtNode()     {}
func (*CallExpr) FlowCtrlNode() {}

func (n *CallExpr) Pos() token.Pos     { return n.LeftParenPos }
func (n *CallExpr) Type() types.Type   { return n.ResultType }
func (n *CallExpr) From() *Block       { return n.FromBlock }
func (n *CallExpr) SetFrom(blk *Block) { n.FromBlock = blk }

func (n *CallExpr) String() string {
	ellipsis := ``
	if n.Expanded {
		ellipsis = `...`
	}
	return paren(n.Fun) + `(` + csvString(n.Args) + ellipsis + `)`
}

func (n *CallExpr) ChildCount() int { return 2 + len(n.Args) }
func (n *CallExpr) Children(yield ChildYield) {
	_ = YieldNode(&n.Fun, yield) &&
		YieldSlice(&n.Args, yield) &&
		YieldNode(&n.Follow, yield)
}

func (n *CallExpr) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Fun = c.Clone(n.Fun)
	n2.Args = c.CloneSlice(n.Args)
	n2.Follow = c.Copy(n.Follow)
	return n2
}
