package ir

import (
	"go/token"
	"go/types"

	"github.com/Grant-Nelson/Gozer/avail/assert"
)

type BuiltinRef struct {
	RefPos  token.Pos
	Builtin *types.Builtin
}

var (
	_ Expr = (*BuiltinRef)(nil)
	_ Stmt = (*BuiltinRef)(nil)
	_ Ref  = (*BuiltinRef)(nil)
)

func (*BuiltinRef) ExprNode() {}
func (*BuiltinRef) StmtNode() {}
func (*BuiltinRef) RefNode()  {}

func (n *BuiltinRef) Pos() token.Pos       { return n.RefPos }
func (n *BuiltinRef) Type() types.Type     { return n.Builtin.Type() }
func (n *BuiltinRef) Object() types.Object { return n.Builtin }
func (n *BuiltinRef) String() string       { return toString(n.Builtin) }
func (n *BuiltinRef) Clone(c *Cloner) Node { return c.ShallowCopy(n) }

func NewBuiltin(name string, pos token.Pos) *BuiltinRef {
	obj := types.Universe.Lookup(name)
	assert.NotNilI(obj)
	bo, ok := obj.(*types.Builtin)
	assert.True(ok)
	return &BuiltinRef{
		RefPos:  pos,
		Builtin: bo,
	}
}

func NewBuiltinCall(name string, pos token.Pos, resultType types.Type, args ...Expr) *CallExpr {
	return &CallExpr{
		LeftParenPos: pos,
		Fun:          NewBuiltin(name, pos),
		Args:         args,
		ResultType:   resultType,
	}
}
