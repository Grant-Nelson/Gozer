package astTools

import (
	"go/ast"
	"go/token"

	"github.com/Grant-Nelson/Gozer/avail/iterator"
	"github.com/Grant-Nelson/Gozer/avail/predicate"
)

type DeclSpecIteratorValue struct {
	File       *ast.File
	DeclIndex  int
	SpecIndex  int
	FuncDecl   *ast.FuncDecl
	GenDecl    *ast.GenDecl
	TypeSpec   *ast.TypeSpec
	ValueSpec  *ast.ValueSpec
	ImportSpec *ast.ImportSpec
	Node       ast.Node
}

func (ds *DeclSpecIteratorValue) Pos() token.Pos {
	return ds.Node.Pos()
}

func JoinComments(cgs ...*ast.CommentGroup) *ast.CommentGroup {
	result := []*ast.Comment{}
	for _, cg := range cgs {
		if cg != nil {
			result = append(result, cg.List...)
		}
	}
	if len(result) <= 0 {
		return nil
	}
	return &ast.CommentGroup{List: result}
}

func (ds *DeclSpecIteratorValue) Comments() *ast.CommentGroup {
	switch {
	case ds.FuncDecl != nil:
		return JoinComments(ds.FuncDecl.Doc)
	case ds.TypeSpec != nil:
		if ds.SpecIndex > 0 {
			return JoinComments(ds.TypeSpec.Doc, ds.TypeSpec.Comment)
		}
		return JoinComments(ds.GenDecl.Doc, ds.TypeSpec.Doc, ds.TypeSpec.Comment)
	case ds.ValueSpec != nil:
		if ds.SpecIndex > 0 {
			return JoinComments(ds.ValueSpec.Doc, ds.ValueSpec.Comment)
		}
		return JoinComments(ds.GenDecl.Doc, ds.ValueSpec.Doc, ds.ValueSpec.Comment)
	case ds.ImportSpec != nil:
		if ds.SpecIndex > 0 {
			return JoinComments(ds.ImportSpec.Doc, ds.ImportSpec.Comment)
		}
		return JoinComments(ds.GenDecl.Doc, ds.ImportSpec.Doc, ds.ImportSpec.Comment)
	}
	return nil
}

func newDeclSpecIteratorFunc(f *ast.File, i int, d *ast.FuncDecl) *DeclSpecIteratorValue {
	return &DeclSpecIteratorValue{File: f, DeclIndex: i, FuncDecl: d, SpecIndex: -1, Node: d}
}

func newDeclSpecIteratorType(f *ast.File, i, j int, d *ast.GenDecl, s *ast.TypeSpec) *DeclSpecIteratorValue {
	return &DeclSpecIteratorValue{File: f, DeclIndex: i, SpecIndex: j, GenDecl: d, TypeSpec: s, Node: s}
}

func newDeclSpecIteratorValue(f *ast.File, i, j int, d *ast.GenDecl, s *ast.ValueSpec) *DeclSpecIteratorValue {
	return &DeclSpecIteratorValue{File: f, DeclIndex: i, SpecIndex: j, GenDecl: d, ValueSpec: s, Node: s}
}

func newDeclSpecIteratorImport(f *ast.File, i, j int, d *ast.GenDecl, s *ast.ImportSpec) *DeclSpecIteratorValue {
	return &DeclSpecIteratorValue{File: f, DeclIndex: i, SpecIndex: j, GenDecl: d, ImportSpec: s, Node: s}
}

// DeclSpecs iterates through all the declarations and
// specifications in the file.
func DeclSpecs(f *ast.File) iterator.Iterator[*DeclSpecIteratorValue] {
	return func(yield func(v *DeclSpecIteratorValue) bool) {
		for i, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !yield(newDeclSpecIteratorFunc(f, i, d)) {
					return
				}
			case *ast.GenDecl:
				for j, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.ImportSpec:
						if !yield(newDeclSpecIteratorImport(f, i, j, d, s)) {
							return
						}
					case *ast.TypeSpec:
						if !yield(newDeclSpecIteratorType(f, i, j, d, s)) {
							return
						}
					case *ast.ValueSpec:
						if !yield(newDeclSpecIteratorValue(f, i, j, d, s)) {
							return
						}
					}
				}
			}
		}
	}
}

func IsPos[T interface{ Pos() token.Pos }](p token.Pos) predicate.Predicate[T] {
	return func(t T) bool { return t.Pos() == p }
}

func FuncDecls(f *ast.File) iterator.Iterator[*DeclSpecIteratorValue] {
	return func(yield func(v *DeclSpecIteratorValue) bool) {
		for i, decl := range f.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if ok && !yield(newDeclSpecIteratorFunc(f, i, d)) {
				return
			}
		}
	}
}

func FindFuncDecl(f *ast.File, p token.Pos) *DeclSpecIteratorValue {
	d, _ := FuncDecls(f).Where(IsPos[*DeclSpecIteratorValue](p)).First()
	return d
}

func ValueSpecs(f *ast.File) iterator.Iterator[*DeclSpecIteratorValue] {
	return func(yield func(v *DeclSpecIteratorValue) bool) {
		for i, decl := range f.Decls {
			if d, ok := decl.(*ast.GenDecl); ok {
				for j, spec := range d.Specs {
					s, ok := spec.(*ast.ValueSpec)
					if ok && !yield(newDeclSpecIteratorValue(f, i, j, d, s)) {
						return
					}
				}
			}
		}
	}
}

func FindValueSpecs(f *ast.File, p token.Pos) *DeclSpecIteratorValue {
	d, _ := ValueSpecs(f).Where(IsPos[*DeclSpecIteratorValue](p)).First()
	return d
}

func TypeSpecs(f *ast.File) iterator.Iterator[*DeclSpecIteratorValue] {
	return func(yield func(v *DeclSpecIteratorValue) bool) {
		for i, decl := range f.Decls {
			if d, ok := decl.(*ast.GenDecl); ok {
				for j, spec := range d.Specs {
					s, ok := spec.(*ast.TypeSpec)
					if ok && !yield(newDeclSpecIteratorType(f, i, j, d, s)) {
						return
					}
				}
			}
		}
	}
}

func FindTypeSpec(f *ast.File, p token.Pos) *DeclSpecIteratorValue {
	d, _ := TypeSpecs(f).Where(IsPos[*DeclSpecIteratorValue](p)).First()
	return d
}
