package ir

import (
	"go/token"
	"strings"
)

// IfStmt node that represents an if-statement.
type IfStmt struct {
	IfPos token.Pos // position of "if" keyword
	Init  Stmt      // initialization statement; or nil
	Cond  Expr      // condition
	Body  []Stmt
	Else  []Stmt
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

func (n *IfStmt) Children(yield func(Node) bool) {
	_ = YieldNode(n.Init, yield) &&
		YieldNode(n.Cond, yield) &&
		YieldSlice(n.Body, yield) &&
		YieldSlice(n.Else, yield)
}
