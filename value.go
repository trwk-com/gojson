package gojson

type (
	Value interface {
		Type() Type
	}

	Scalar interface {
		Value
		Equals(other Scalar) bool
	}
)
