package ir

import "go/token"

// SelectStmt is a node that represents a select statement.
type SelectStmt struct {
	// SelectPos is the position of "select" keyword
	SelectPos token.Pos
	Body      []*CommClause
}

var (
	_ Stmt   = (*SelectStmt)(nil)
	_ Parent = (*SelectStmt)(nil)
)

func (*SelectStmt) StmtNode() {}

func (n *SelectStmt) Pos() token.Pos { return n.SelectPos }

func (n *SelectStmt) String() string {
	return `select` + bodyString(n.Body)
}

func (n *SelectStmt) ChildCount() int { return len(n.Body) }

func (n *SelectStmt) Children(yield ChildYield) {
	_ = YieldSlice(&n.Body, yield)
}

func (n *SelectStmt) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Body = c.CloneSlice(n.Body)
	return n2
}
