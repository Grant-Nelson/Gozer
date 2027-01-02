package composure

import (
	"fmt"

	"github.com/Grant-Nelson/Gozer/compiler/ir/enums/composureKind"
)

type Integer[T uint64 | int64] struct {
	max T
	min T
}

func (c *Integer[T]) Maximum() T { return c.max }
func (c *Integer[T]) Minimum() T { return c.min }

func (c *Integer[T]) Kind() composureKind.ComposureKind {
	var zero T
	switch any(zero).(type) {
	case uint64:
		return composureKind.UnsignedInteger
	default: // int64
		return composureKind.SignedInteger
	}
}

func (c *Integer[T]) String() string {
	return fmt.Sprintf(`[%d..%d]`, c.min, c.max)
}
