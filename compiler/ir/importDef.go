package ir

import (
	"go/token"
	"go/types"
	"slices"
)

// ImportDef is the declaration for a single import.
type ImportDef struct {
	PkgObj *types.PkgName

	// Refs are all the references to this import.
	// These are not walked as children of this reference.
	Refs []*ImportRef
}

var (
	_ Def  = (*ImportDef)(nil)
	_ Stmt = (*ImportDef)(nil)
)

func (*ImportDef) DefNode()  {}
func (*ImportDef) StmtNode() {}

func (n *ImportDef) Pos() token.Pos       { return n.PkgObj.Pos() }
func (n *ImportDef) Type() types.Type     { return n.PkgObj.Type() }
func (n *ImportDef) Object() types.Object { return n.PkgObj }
func (n *ImportDef) RefCount() int        { return len(n.Refs) }
func (n *ImportDef) String() string       { return `import ` + toString(n.PkgObj) }

func (n *ImportDef) Ref(refPos token.Pos) *ImportRef {
	// Do not assume the references are sorted.
	i := slices.IndexFunc(n.Refs, posMatch[*ImportRef](refPos))
	if i >= 0 {
		return n.Refs[i]
	}
	ref := &ImportRef{
		RefPos: refPos,
		Def:    n,
	}
	n.Refs = append(n.Refs, ref)
	slices.SortFunc(n.Refs, cmpPos)
	return ref
}
