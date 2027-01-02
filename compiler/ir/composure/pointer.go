package composure

import "github.com/Grant-Nelson/Gozer/compiler/ir/enums/composureKind"

func AlwaysNil() *Nullability { return &Nullability{flag: nilFlagNil} }
func NeverNil() *Nullability  { return &Nullability{flag: nilFlagNotNil} }
func MaybeNil() *Nullability  { return &Nullability{flag: nilFlagMaybeNil} }

type nilFlag byte

const (
	nilFlagInvalid  = nilFlag(0b00)
	nilFlagNil      = nilFlag(0b01)
	nilFlagNotNil   = nilFlag(0b10)
	nilFlagMaybeNil = nilFlag(0b11)
)

// Nullability is the composure of a pointer answering if the pointer
// is nil or not-nil at a specific point in the code.
type Nullability struct{ flag nilFlag }

// Invalid indicates that the pointer may not be nil and may not be not-nil
// meaning it can not be set to any value.
//
// This occurs if a pointer is always nil and is passed through a not-nil
// check (e.g. `v != nil`) or is always not-nil and is passed through a nil
// check (e.g. `v == nil`). In those cases, the check will always be false.
// This can be used to simplify an if-statement or other conditional and
// possibly remove parts like "then" or "else" part of an if-statement.
func (c *Nullability) Invalid() bool { return c.flag == nilFlagInvalid }

// AlwaysNil indicates that the pointer is always nil.
func (c *Nullability) AlwaysNil() bool { return c.flag == nilFlagNil }

// NeverNil indicates that the pointer is never nil.
func (c *Nullability) NeverNil() bool { return c.flag == nilFlagNotNil }

// NeverNil indicates that the pointer maybe nil or maybe not-nil.
func (c *Nullability) MaybeNil() bool { return c.flag == nilFlagMaybeNil }

// CanBeNil indicates that the pointer is always nil or maybe nil.
func (c *Nullability) CanBeNil() bool { return c.flag&nilFlagNil != 0 }

// CanBeNil indicates that the pointer is never nil or maybe not-nil.
func (c *Nullability) CanBeNotNil() bool { return c.flag&nilFlagNotNil != 0 }

// AssignTo updates this composure to be the same nullability as the
// other composure.
//
// This can be used when a pointer is assigned or when a comparison is
// performed between two pointers. For example, if this, `x`, is a maybe nil
// and the other, `y`, is a never nil, then when they are compared, `x == y`,
// `x` must be ...
//
// TODO: Finish this comment and think through the consequences.
func (c *Nullability) AssignTo(other *Nullability) { c.flag = other.flag }

// Allow updates this composure to allow the nullability from the other
// composure. For example, if this is never nil and the other is always nil,
// then this will be changed to maybe nil.
func (c *Nullability) Allow(other *Nullability) { c.flag |= other.flag }

// Allow updates this composure to no longer allow the nullability from the
// other composure. For example, if this is maybe nil and the other is
// always nil, then this will be changed to never nil.
//
// This can be used when a comparison is performed between two pointers.
//
// TODO: Finish this comment with when disallow occurs during a comparison.
func (c *Nullability) Disallow(other *Nullability) { c.flag &^= other.flag }

func (c *Nullability) Clone() Composure { return &Nullability{flag: c.flag} }

func (c *Nullability) Kind() composureKind.ComposureKind {
	return composureKind.Nullability
}

func (c *Nullability) String() string {
	switch c.flag {
	case nilFlagNil:
		return `always nil`
	case nilFlagNotNil:
		return `always not-nil`
	case nilFlagMaybeNil:
		return `maybe nil`
	default:
		return `invalid nil`
	}
}
