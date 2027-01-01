package ir

import "go/token"

// A GoStmt node represents a go statement.
type GoStmt struct {
	// GoPos is the position of "go" keyword.
	GoPos token.Pos
	Call  *CallExpr
}

var (
	_ Stmt   = (*GoStmt)(nil)
	_ Parent = (*GoStmt)(nil)
)

func (*GoStmt) StmtNode() {}

func (n *GoStmt) Pos() token.Pos  { return n.GoPos }
func (n *GoStmt) String() string  { return `go ` + toString(n.Call) }
func (n *GoStmt) ChildCount() int { return 1 }

func (n *GoStmt) Children(yield ChildYield) {
	_ = YieldNode(&n.Call, yield)
}

func (n *GoStmt) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Call = c.Clone(n.Call)
	return n2
}
