package ir

import (
	"go/token"
	"go/types"
)

// FuncRef is an identifier referencing a function or method.
type FuncRef struct {
	// RefPos is the identifier position for this reference.
	RefPos token.Pos

	// Def is the definition this reference is referencing.
	Def *FuncDef

	// TypeArgs are the type arguments to instantiate a generic function.
	// These are in the same order as in the definition's type object.
	// If empty then the type was not instantiated or not generic.
	TypeArgs []types.Type

	// Instance is the instance type for the signature of the function.
	// This includes the type arguments for the reference. For example,
	// if the declaration is `Foo[T any]`, this reference may be `Foo[ int ]`.
	Instance types.Type

	// TODO: Add FreeVars, Captures, Receivers
}

var (
	_ Expr = (*FuncRef)(nil)
	_ Stmt = (*FuncRef)(nil)
	_ Ref  = (*FuncRef)(nil)
)

func (*FuncRef) ExprNode() {}
func (*FuncRef) StmtNode() {}
func (*FuncRef) RefNode()  {}

func (n *FuncRef) Pos() token.Pos       { return n.RefPos }
func (n *FuncRef) Type() types.Type     { return n.Instance }
func (n *FuncRef) Object() types.Object { return n.Def.FuncObj }
func (n *FuncRef) Name() string         { return n.Def.Name() }
func (n *FuncRef) FullName() string     { return n.Def.FullName() }

func (n *FuncRef) String() string {
	fn := n.FullName()
	if len(n.TypeArgs) > 0 {
		fn += `[` + csvString(n.TypeArgs) + `]`
	}
	return fn
}

func (n *FuncRef) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Def = c.Copy(n.Def)
	return n2
}
