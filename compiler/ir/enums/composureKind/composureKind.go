package composureKind

type ComposureKind uint8

const (
	Invalid = ComposureKind(iota)
	Nullability
	SignedInteger
	UnsignedInteger
)

func (b ComposureKind) Valid() bool {
	return b >= Nullability && b <= UnsignedInteger
}

func (b ComposureKind) String() string {
	switch b {
	case Nullability:
		return `nullability`
	case SignedInteger:
		return `signed integer`
	case UnsignedInteger:
		return `unsigned integer`
	default:
		return `invalid`
	}
}
