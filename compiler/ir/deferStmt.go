package ir

import "go/token"

// DeferStmt is a node that represents a defer statement.
type DeferStmt struct {
	// Defer is the position of "defer" keyword
	Defer token.Pos

	// Call is the function call expression that is being deferred.
	Call *CallExpr
}

var (
	_ Stmt   = (*DeferStmt)(nil)
	_ Parent = (*DeferStmt)(nil)
)

func (*DeferStmt) StmtNode() {}

func (n *DeferStmt) Pos() token.Pos  { return n.Defer }
func (n *DeferStmt) String() string  { return `defer ` + toString(n.Call) }
func (n *DeferStmt) ChildCount() int { return 1 }

func (n *DeferStmt) Children(yield ChildYield) {
	_ = YieldNode(&n.Call, yield)
}

func (n *DeferStmt) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Call = c.Clone(n.Call)
	return n2
}
