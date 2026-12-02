package ir

import (
	"go/types"
)

type Def interface {
	Stmt

	DefNode()

	Type() types.Type

	Object() types.Object

	// RefCount gets the number of references to this definition.
	RefCount() int
}
