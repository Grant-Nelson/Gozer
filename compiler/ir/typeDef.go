package ir

import (
	"go/token"
	"go/types"
	"slices"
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
	Fields []*VarDef

	// Methods are the functions that have this type or
	// the pointer for this type as the receiver.
	Methods []*FuncDef

	// Refs are all the references to this type.
	// If this type is generic then the reference may have the
	// type arguments for partial or full instantiation.
	// These are not walked as children of this reference.
	Refs []*TypeRef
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
func (n *TypeDef) Object() types.Object { return n.TypeObj }
func (n *TypeDef) ChildCount() int      { return len(n.Directives) + len(n.Methods) }
func (n *TypeDef) RefCount() int        { return len(n.Refs) }

func (n *TypeDef) Ref(refPos token.Pos) *TypeRef {
	// Do not assume the references are sorted.
	i := slices.IndexFunc(n.Refs, posMatch[*TypeRef](refPos))
	if i >= 0 {
		return n.Refs[i]
	}
	ref := &TypeRef{
		RefPos: refPos,
		Def:    n,
		// TypeArgs and Instance are not set here
	}
	n.Refs = append(n.Refs, ref)
	slices.SortFunc(n.Refs, cmpPos)
	return ref
}

func (n *TypeDef) String() string {
	comment := trimComment(n.Comment)
	result := `<missing type obj>`
	if n.TypeObj != nil {
		result = toString(n.TypeObj)
	}
	tail := ``
	if len(n.Methods) > 0 {
		tail = nlStr + linesString(n.Methods)
	}
	return comment + result + tail
}

func (n *TypeDef) Children(yield func(Node) bool) {
	_ = YieldSlice(n.Directives, yield) &&
		YieldSlice(n.Methods, yield)
}
