package composure

import (
	"github.com/Grant-Nelson/Gozer/avail/faults"
	"github.com/Grant-Nelson/Gozer/compiler/ir/enums/composureKind"
)

type Composure interface {
	Clone() Composure
	Kind() composureKind.ComposureKind
	String() string
}

func unexpectedUpdate(orig, other Composure) *faults.Fault {
	return faults.New(`unexpected update combination`).
		WithTypeOf(`orig type`, orig).
		WithTypeOf(`other type`, other).
		With(`orig`, orig).
		With(`other`, other)
}
