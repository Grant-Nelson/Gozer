package ir

import (
	"go/token"
	"strings"
)

// IfStmt node that represents an if-statement.
type IfStmt struct {
	// IfPos is the position of "if" keyword.
	IfPos token.Pos
	// Init is the initialization statement; or nil
	Init Stmt
	// Cond is the switch condition of the if-statement.
	Cond Expr
	Body []Stmt
	Else []Stmt
}

var (
	_ Stmt   = (*IfStmt)(nil)
	_ Parent = (*IfStmt)(nil)
)

func (*IfStmt) StmtNode() {}

func (n *IfStmt) Pos() token.Pos { return n.IfPos }

func (n *IfStmt) String() string {
	init := ``
	if n.Init != nil {
		init = toString(n.Init) + `; `
	}
	str := `if (` + init + toString(n.Cond) + `)` + bodyString(n.Body)
	if len(n.Else) <= 0 {
		return str
	}

	if strings.HasSuffix(str, `}`) {
		str += ` else`
	} else {
		str += "\nelse"
	}
	if len(n.Else) == 1 {
		if elseIf, ok := n.Else[0].(*IfStmt); ok {
			return str + ` ` + toString(elseIf)
		}
	}
	return str + bodyString(n.Else)
}

func (n *IfStmt) ChildCount() int { return 2 + len(n.Body) + len(n.Else) }

func (n *IfStmt) Children(yield ChildYield) {
	_ = YieldNode(&n.Init, yield) &&
		YieldNode(&n.Cond, yield) &&
		YieldSlice(&n.Body, yield) &&
		YieldSlice(&n.Else, yield)
}

func (n *IfStmt) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Init = c.Clone(n.Init)
	n2.Cond = c.Clone(n.Cond)
	n2.Body = c.CloneSlice(n.Body)
	n2.Else = c.CloneSlice(n.Else)
	return n2
}
