package ir

import "go/token"

// PanicStmt is a node that represents a panic statement.
type PanicStmt struct {
	// PanicPos is the position of "panic" keyword.
	PanicPos token.Pos

	// FromBlock is the pointer to the block this panic is part of.
	FromBlock *Block

	// Value of the panic.
	Value Expr
}

var (
	_ Stmt     = (*PanicStmt)(nil)
	_ FlowCtrl = (*PanicStmt)(nil)
	_ Parent   = (*PanicStmt)(nil)
)

func (*PanicStmt) StmtNode()     {}
func (*PanicStmt) FlowCtrlNode() {}

func (n *PanicStmt) Pos() token.Pos     { return n.PanicPos }
func (n *PanicStmt) String() string     { return `panic ` + toString(n.Value) }
func (n *PanicStmt) From() *Block       { return n.FromBlock }
func (n *PanicStmt) SetFrom(blk *Block) { n.FromBlock = blk }
func (n *PanicStmt) ChildCount() int    { return 1 }

func (n *PanicStmt) Children(yield ChildYield) {
	_ = YieldNode(&n.Value, yield)
}

func (n *PanicStmt) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.FromBlock = c.Copy(n.FromBlock)
	n2.Value = c.Clone(n.Value)
	return n2
}
