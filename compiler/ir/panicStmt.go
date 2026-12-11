package ir

import "go/token"

// PanicStmt is a node that represents a panic statement.
type PanicStmt struct {
	PanicPos token.Pos // position of "panic" keyword
	Value    Expr      // the value of the panic
}

var (
	_ Stmt     = (*PanicStmt)(nil)
	_ FlowCtrl = (*PanicStmt)(nil)
	_ Parent   = (*PanicStmt)(nil)
)

func (*PanicStmt) StmtNode()     {}
func (*PanicStmt) FlowCtrlNode() {}

func (n *PanicStmt) Pos() token.Pos { return n.PanicPos }

func (n *PanicStmt) String() string {
	return `panic ` + toString(n.Value)
}

func (n *PanicStmt) ChildCount() int { return 1 }

func (n *PanicStmt) Children(yield func(Node) bool) {
	_ = YieldNode(n.Value, yield)
}
