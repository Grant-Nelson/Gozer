package astTools

import (
	"go/ast"
	"go/token"

	"github.com/Grant-Nelson/Gozer/avail/iterator"
)

type FieldIteratorValue struct {
	*DeclSpecIteratorValue
	FieldIndex int
	Field      *ast.Field
}

func newFieldIteratorValue(ds *DeclSpecIteratorValue, k int, field *ast.Field) *FieldIteratorValue {
	return &FieldIteratorValue{DeclSpecIteratorValue: ds, FieldIndex: k, Field: field}
}

func TypeFields(t *ast.TypeSpec) iterator.Iterator[*ast.Field] {
	if t != nil && t.Type != nil {
		if s, ok := t.Type.(*ast.StructType); ok && s.Fields != nil {
			return iterator.Iterate(s.Fields.List)
		}
	}
	return iterator.Empty[*ast.Field]()
}

func TypeSpecFields(f *ast.File) iterator.Iterator[*FieldIteratorValue] {
	return func(yield func(*FieldIteratorValue) bool) {
		for d := range TypeSpecs(f) {
			if s, ok := d.TypeSpec.Type.(*ast.StructType); ok && s.Fields != nil {
				for k, fd := range s.Fields.List {
					if !yield(newFieldIteratorValue(d, k, fd)) {
						return
					}
				}
			}
		}
	}
}

func FindTypeSpecField(f *ast.File, p token.Pos) *FieldIteratorValue {
	d, _ := TypeSpecFields(f).Where(IsPos[*FieldIteratorValue](p)).First()
	return d
}
