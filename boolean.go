package gojson

type (
	Boolean bool

	BooleanMarshalError struct {
		Text string
	}
)

func (Boolean) Type() Type { return TypeBoolean }

func (v Boolean) Equals(other Scalar) bool {
	if o, ok := other.(Boolean); ok {
		return v == o
	}

	return false
}

func (v Boolean) AppendJson(ctx MarshalContext, path Path, w Writer) error {
	if v {
		return WriteString(ctx, path, w, TrueString)
	}

	return WriteString(ctx, path, w, FalseString)
}

func (v Boolean) MarshalJson(ctx MarshalContext, path Path) (string, error) {
	if v {
		return TrueString, nil
	}

	return FalseString, nil
}

func (v *Boolean) UnmarshalJson(ctx MarshalContext, path Path, data string) error {
	switch data {
	case TrueString:
		*v = True
		return nil
	case FalseString:
		*v = False
		return nil
	}

	return ctx.AddError(path, BooleanMarshalError{Text: data})
}

func (e BooleanMarshalError) Error() string {
	return "invalid boolean value: " + e.Text
}

const (
	True        Boolean = true
	False       Boolean = false
	TypeBoolean Type    = "boolean"

	TrueString  string = "true"
	FalseString string = "false"
)

var (
	_ Scalar      = True
	_ Appender    = True
	_ Marshaler   = True
	_ Unmarshaler = (*Boolean)(nil)
	_ error       = BooleanMarshalError{}
)
