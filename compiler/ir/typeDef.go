package ir

import (
	"go/token"
	"go/types"
	"strings"
)

type TypeDef struct {
	// Comment for this type declaration.
	Comment string

	// Directives attached to this type declaration.
	Directives []Directive

	// TypeObj is the object type for this type definition.
	TypeObj *types.TypeName

	// Fields are the fields for this type is the type
	// is has an underlying struct or for synthesized fields.
	Fields []VarDef

	// Methods are the functions that have this type or
	// the pointer for this type as the receiver.
	Methods []*FuncDef
}

var (
	_ Def    = (*TypeDef)(nil)
	_ Stmt   = (*TypeDef)(nil)
	_ Parent = (*TypeDef)(nil)
)

func (*TypeDef) DefNode()  {}
func (*TypeDef) StmtNode() {}

func (n *TypeDef) Pos() token.Pos       { return n.TypeObj.Pos() }
func (n *TypeDef) Type() types.Type     { return n.TypeObj.Type() }
func (n *TypeDef) Name() string         { return n.TypeObj.Name() }
func (n *TypeDef) Object() types.Object { return n.TypeObj }
func (n *TypeDef) ChildCount() int      { return len(n.Directives) + len(n.Methods) }

func (n *TypeDef) Ref(refPos token.Pos) *TypeRef {
	return &TypeRef{
		RefPos: refPos,
		Def:    n,
		// TypeArgs and Instance are not set here
	}
}

func (n *TypeDef) String() string {
	buf := &strings.Builder{}
	buf.WriteString(trimComment(n.Comment))
	buf.WriteString(directiveLinesString(n.Directives))

	if n.TypeObj != nil {
		buf.WriteString(toString(n.TypeObj))
	} else {
		buf.WriteString(`<missing type obj>`)
	}

	if len(n.Methods) > 0 {
		buf.WriteString(nlStr)
		buf.WriteString(linesString(n.Methods))
	}
	return buf.String()
}

func (n *TypeDef) Children(yield ChildYield) {
	_ = YieldSlice(&n.Directives, yield) &&
		YieldSlice(&n.Methods, yield)
}

func (n *TypeDef) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.Directives = c.CloneSlice(n.Directives)
	n2.Fields = c.CloneSlice(n.Fields)
	n2.Methods = c.CloneSlice(n.Methods)
	return n2
}
