package ir

import (
	"go/token"
	"go/types"
	"strings"
)

// GlobalRef is an identifier referencing a package level variable.
type GlobalRef struct {
	// RefPos is the identifier position for this reference.
	RefPos token.Pos

	// Def is the definition this reference is referencing.
	Def *GlobalDef

	// Pointer indicates this reference uses the package-level
	// variable as a pointer.
	Pointer bool
}

var (
	_ Expr   = (*GlobalRef)(nil)
	_ Stmt   = (*GlobalRef)(nil)
	_ Ref    = (*GlobalRef)(nil)
	_ VarRef = (*GlobalRef)(nil)
)

func (*GlobalRef) ExprNode()   {}
func (*GlobalRef) StmtNode()   {}
func (*GlobalRef) RefNode()    {}
func (*GlobalRef) VarRefNode() {}

func (n *GlobalRef) Pos() token.Pos { return n.RefPos }

// Object is the definition's object so will not be a pointer
// even if this reference is a pointer.
func (n *GlobalRef) Object() types.Object { return n.Def.Object() }
func (n *GlobalRef) Kind() types.VarKind  { return n.Def.Kind() }

func (n *GlobalRef) Type() types.Type {
	if n.Pointer {
		return types.NewPointer(n.Def.Type())
	}
	return n.Def.Type()
}

func (n *GlobalRef) String() string {
	buf := &strings.Builder{}
	buf.WriteString(`global ref `)
	buf.WriteString(n.Object().Name())
	buf.WriteString(` `)
	if n.Pointer {
		buf.WriteString(`*`)
	}
	buf.WriteString(toString(n.Def.Type()))
	return buf.String()
}

func (n *GlobalRef) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Def = c.Copy(n.Def)
	return n2
}
