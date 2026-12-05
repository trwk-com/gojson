package gojson

type (
	Integer int64
	Number  float64
)

const (
	TypeInteger Type = "integer"
	TypeNumber  Type = "number"
)

var (
	_ Scalar      = Integer(0)
	_ Appender    = Integer(0)
	_ Marshaler   = Integer(0)
	_ Unmarshaler = (*Integer)(nil)
	_ Scalar      = Number(0)
	_ Appender    = Number(0)
	_ Marshaler   = Number(0)
	_ Unmarshaler = (*Number)(nil)
)
