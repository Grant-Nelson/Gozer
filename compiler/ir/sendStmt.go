package ir

import "go/token"

// SendStmt is a node that represents a send statement.
type SendStmt struct {
	// ArrowPos is the position of "<-"
	ArrowPos token.Pos

	// FromBlock is the pointer to the block this send is part of.
	FromBlock *Block

	// Chan is the expression for the channel to send to.
	Chan Expr

	// Value is the expression for the value to send.
	Value Expr

	// Follow is the block to goto after this channel returns.
	Follow *Block
}

var (
	_ Stmt     = (*SendStmt)(nil)
	_ FlowCtrl = (*SendStmt)(nil)
	_ Parent   = (*SendStmt)(nil)
)

func (*SendStmt) StmtNode()     {}
func (*SendStmt) FlowCtrlNode() {}

func (n *SendStmt) Pos() token.Pos     { return n.ArrowPos }
func (n *SendStmt) From() *Block       { return n.FromBlock }
func (n *SendStmt) SetFrom(blk *Block) { n.FromBlock = blk }
func (n *SendStmt) ChildCount() int    { return 2 }

func (n *SendStmt) Children(yield ChildYield) {
	_ = YieldNode(&n.Chan, yield) &&
		YieldNode(&n.Value, yield)
}

func (n *SendStmt) String() string {
	return toString(n.Chan) + `<-` + toString(n.Value)
}

func (n *SendStmt) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.FromBlock = c.Copy(n.FromBlock)
	n2.Chan = c.Clone(n.Chan)
	n2.Value = c.Clone(n.Value)
	n2.Follow = c.Copy(n.Follow)
	return n2
}
