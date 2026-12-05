package gojson

import "strings"

type (
	Array[T Value] []T
)

func (Array[T]) Type() Type { return TypeArray }

func (v Array[T]) AppendJson(ctx MarshalContext, path Path, w Writer) error {
	if err := WriteByte(ctx, path, w, '['); err != nil {
		return err
	}

	for idx, itm := range v {
		if idx > 0 {
			if err := WriteByte(ctx, path, w, ','); err != nil {
				return err
			}
		}

		if err := Append(ctx, path, w, itm); err != nil {
			return err
		}
	}

	return WriteByte(ctx, path, w, ']')
}

func (v Array[T]) MarshalJson(ctx MarshalContext, path Path) (string, error) {
	buf := strings.Builder{}

	if err := v.AppendJson(ctx, path, &buf); err != nil {
		return buf.String(), err
	}

	return buf.String(), nil
}

func (v *Array[T]) UnmarshalJson(ctx MarshalContext, path Path, data string) error {

}

const TypeArray Type = "array"

var (
	_ Value       = Array[Boolean]{}
	_ Appender    = Array[Boolean]{}
	_ Marshaler   = Array[Boolean]{}
	_ Unmarshaler = (*Array[Boolean])(nil)
)
