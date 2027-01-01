package ir

import "go/token"

// ReturnStmt is a node that represents a return statement.
type ReturnStmt struct {
	// ReturnPos is the position of "return" keyword
	ReturnPos token.Pos

	// FromBlock is the pointer to the block this return is part of.
	FromBlock *Block

	// Results is the result expressions; or nil if void
	Results []Expr
}

var (
	_ Stmt     = (*ReturnStmt)(nil)
	_ FlowCtrl = (*ReturnStmt)(nil)
	_ Parent   = (*ReturnStmt)(nil)
)

func (*ReturnStmt) StmtNode()     {}
func (*ReturnStmt) FlowCtrlNode() {}

func (n *ReturnStmt) Pos() token.Pos     { return n.ReturnPos }
func (n *ReturnStmt) From() *Block       { return n.FromBlock }
func (n *ReturnStmt) SetFrom(blk *Block) { n.FromBlock = blk }
func (n *ReturnStmt) ChildCount() int    { return len(n.Results) }

func (n *ReturnStmt) Children(yield ChildYield) {
	_ = YieldSlice(&n.Results, yield)
}

func (n *ReturnStmt) String() string {
	if len(n.Results) <= 0 {
		return `return`
	}
	return `return ` + csvString(n.Results)
}

func (n *ReturnStmt) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.FromBlock = c.Copy(n.FromBlock)
	n2.Results = c.CloneSlice(n.Results)
	return n2
}
