package ir

import (
	"fmt"
	"go/token"
	"go/types"
	"strings"
)

// PhiExpr is a node that represents a SSA Phi expression.
//
// See: https://en.wikipedia.org/wiki/Static_single-assignment_form
type PhiExpr struct {
	// Hint is optional information to help when debugging.
	Hint string

	// PhiPos is the position of the phi.
	PhiPos token.Pos

	// Blocks are the prior block reference used to select the value.
	Blocks []*Block

	// Values are the values corresponding to the prior block.
	Values []Expr

	// ResultType is the type resulting from this phi expression.
	ResultType types.Type
}

var (
	_ Expr   = (*PhiExpr)(nil)
	_ Stmt   = (*PhiExpr)(nil)
	_ Parent = (*PhiExpr)(nil)
)

func (*PhiExpr) ExprNode() {}
func (*PhiExpr) StmtNode() {}

func (n *PhiExpr) Pos() token.Pos   { return n.PhiPos }
func (n *PhiExpr) Type() types.Type { return n.ResultType }

func (n *PhiExpr) String() string {
	parts := make([]string, len(n.Blocks))
	for i, blk := range n.Blocks {
		part := fmt.Sprintf(`%d: %s`, blk.Index, toString(n.Values[i]))
		parts = append(parts, part)
	}
	return `Φ{` + strings.Join(parts, `, `) + `}`
}

func (n *PhiExpr) ChildCount() int { return 2 }
func (n *PhiExpr) Children(yield func(Node) bool) {
	for _, v := range n.Values {
		_ = YieldNode(v, yield)
	}
}
