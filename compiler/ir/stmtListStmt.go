package ir

import (
	"go/token"
)

// StmtListStmt is a node that represents a statement list.
// The statement list is typically from a block that that has been braced
// meaning that typically the scope of these statements are local to the list.
type StmtListStmt struct {
	List []Stmt
}

var (
	_ Stmt   = (*StmtListStmt)(nil)
	_ Parent = (*StmtListStmt)(nil)
)

func (*StmtListStmt) StmtNode() {}

func (n *StmtListStmt) Pos() token.Pos {
	if len(n.List) > 0 {
		return n.List[0].Pos()
	}
	return token.NoPos
}

func (n *StmtListStmt) String() string {
	return bodyString(n.List)
}

func (n *StmtListStmt) ChildCount() int { return len(n.List) }

func (n *StmtListStmt) Children(yield ChildYield) {
	_ = YieldSlice(&n.List, yield)
}

func (n *StmtListStmt) Add[T interface {
	Stmt
	comparable
}](s T) {
	var zero T
	if s != zero {
		n.List = append(n.List, s)
	}
}

func (n *StmtListStmt) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.List = c.CloneSlice(n.List)
	return n2
}
