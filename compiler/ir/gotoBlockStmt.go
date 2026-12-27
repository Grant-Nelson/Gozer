package ir

import (
	"fmt"
	"go/token"
)

// GotoBlockStmt is a flow control statement for a goto jump to another block.
// This is unique to IR and not a mirror of an AST node.
type GotoBlockStmt struct {

	// SrcPos is the location that caused this goto to exist.
	SrcPos token.Pos

	// FromBlock is the pointer to the block this goto is part of.
	FromBlock *Block

	// To is the block this goto jumps to with the arguments
	// that will be passed to
	To *Block

	// Args are the arguments to pass onto the block when invoked.
	Args []Expr
}

var (
	_ Stmt     = (*GotoBlockStmt)(nil)
	_ FlowCtrl = (*GotoBlockStmt)(nil)
	_ Parent   = (*GotoBlockStmt)(nil)
)

func (*GotoBlockStmt) StmtNode()     {}
func (*GotoBlockStmt) FlowCtrlNode() {}

func (n *GotoBlockStmt) Pos() token.Pos     { return n.SrcPos }
func (n *GotoBlockStmt) From() *Block       { return n.FromBlock }
func (n *GotoBlockStmt) SetFrom(blk *Block) { n.FromBlock = blk }
func (n *GotoBlockStmt) ChildCount() int    { return 1 }

func (n *GotoBlockStmt) Children(yield ChildYield) {
	_ = YieldNode(&n.To, yield)
}

func (n *GotoBlockStmt) String() string {
	toBlk := `<nil>`
	if n.To != nil {
		toBlk = fmt.Sprintf(`%d`, n.To.Index)
	}
	args := ``
	if len(n.Args) > 0 {
		args = ` (` + csvString(n.Args) + `)`
	}
	return fmt.Sprintf(`goto %s%s`, toBlk, args)
}

func NewGotoBlockStmt(pos token.Pos, from, to *Block, args ...Expr) *GotoBlockStmt {
	return &GotoBlockStmt{
		SrcPos:    pos,
		FromBlock: from,
		To:        to,
		Args:      args,
	}
}
