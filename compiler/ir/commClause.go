package ir

import "go/token"

// CommClause is a node that represents a case of a select statement.
type CommClause struct {
	// Case is the position of "case" or "default" keyword.
	Case token.Pos

	// Comm is the send or receive statement; nil means default case
	Comm Stmt

	// Body is the statement list; or nil
	Body []Stmt
}

var (
	_ Stmt   = (*CommClause)(nil)
	_ Parent = (*CommClause)(nil)
)

func (*CommClause) StmtNode() {}

func (n *CommClause) Pos() token.Pos { return n.Case }

func (n *CommClause) String() string {
	str := `default:`
	if n.Comm != nil {
		str = `case ` + toString(n.Comm) + `:`
	}
	if len(n.Body) > 0 {
		str += nlStr + linesString(n.Body)
	}
	return str
}

func (n *CommClause) ChildCount() int { return 1 + len(n.Body) }
func (n *CommClause) Children(yield ChildYield) {
	_ = YieldNode(&n.Comm, yield) &&
		YieldSlice(&n.Body, yield)
}

// IsDefault indicates if this is the default case for the switch.
func (n *CommClause) IsDefault() bool { return n.Comm == nil }

func (n *CommClause) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Comm = c.Clone(n.Comm)
	n2.Body = c.CloneSlice(n.Body)
	return n2
}
