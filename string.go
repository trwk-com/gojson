package gojson

import "strings"

type (
	String string
)

func (v String) Type() Type { return TypeString }

func (v String) Equals(other Scalar) bool {
	if o, ok := other.(String); ok {
		return v == o
	}

	return false
}

func (v String) AppendJson(ctx MarshalContext, path Path, w Writer) error {
	if err := WriteByte(ctx, path, w, '"'); err != nil {
		return err
	}

	for _, r := range v {

	}

	return WriteByte(ctx, path, w, '"')
}

func (v String) MarshalJson(ctx MarshalContext, path Path) (string, error) {
	buf := strings.Builder{}

	if err := v.AppendJson(ctx, path, &buf); err != nil {
		return buf.String(), err
	}

	return buf.String(), nil
}

func (v *String) UnmarshalJson(ctx MarshalContext, path Path, data string) error {

}

const (
	TypeString Type = "string"
)

var (
	_ Scalar      = String("")
	_ Appender    = String("")
	_ Marshaler   = String("")
	_ Unmarshaler = (*String)(nil)
)
