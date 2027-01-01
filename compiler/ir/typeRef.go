package ir

import (
	"go/token"
	"go/types"
)

// TypeRef is an identifier referencing a type.
type TypeRef struct {
	// RefPos is the identifier position for this reference.
	RefPos token.Pos

	// Def is the definition this reference is referencing.
	Def *TypeDef

	// TypeArgs are the type arguments to instantiate a generic type.
	// These are in the same order as in the definition's type object.
	// If empty then the type was not instantiated or not generic.
	TypeArgs []types.Type

	// Instance is the instance type for the signature of the type.
	// This includes the type arguments for the reference. For example,
	// if the declaration is `Foo[ T any ]`, this reference may be `Foo[ int ]`.
	Instance types.Type
}

var (
	_ Expr = (*TypeRef)(nil)
	_ Stmt = (*TypeRef)(nil)
	_ Ref  = (*TypeRef)(nil)
)

func (*TypeRef) ExprNode() {}
func (*TypeRef) StmtNode() {}
func (*TypeRef) RefNode()  {}

func (n *TypeRef) Pos() token.Pos       { return n.RefPos }
func (n *TypeRef) Type() types.Type     { return n.Instance }
func (n *TypeRef) Object() types.Object { return n.Def.TypeObj }
func (n *TypeRef) String() string       { return toString(n.Instance) }

func (n *TypeRef) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Def = c.Copy(n.Def)
	return n2
}
