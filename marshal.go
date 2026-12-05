package gojson

import (
	"fmt"
	"strings"
)

type (
	Appender interface {
		AppendJson(ctx MarshalContext, path Path, dest Writer) error
	}

	Marshaler interface {
		MarshalJson(ctx MarshalContext, path Path) (string, error)
	}

	Unmarshaler interface {
		UnmarshalJson(ctx MarshalContext, path Path, data string) error
	}

	MarshalContext interface {
		// Adds a marshaling/unmarshaling error to the context.
		// The path is a dot-separated string that indicates the location of the error in the JSON structure.
		// If err is nil, the method should do nothing and return nil.
		// If an error is returned, the marshal/unmarshal operation should be aborted and the error should be propagated to the caller.
		AddError(path Path, err error) error
	}

	Path []PathItem

	PathItem interface {
		fmt.Stringer
		path()
	}

	PathKey   string
	PathIndex int
)

func Append(ctx MarshalContext, path Path, w Writer, v any) error {
	if v == nil {
		_, err := w.WriteString(string(TypeNull))
		return ctx.AddError(path, err)
	}

	if am, ok := v.(Appender); ok {
		return am.AppendJson(ctx, path, w)
	}

	data, err := Marshal(ctx, path, v)
	if err != nil {
		return err
	}

	_, err = w.WriteString(data)
	return ctx.AddError(path, err)
}

func Marshal(ctx MarshalContext, path Path, v any) (string, error) {
	if v == nil {
		return string(TypeNull), nil
	}

	if m, ok := v.(Marshaler); ok {
		return m.MarshalJson(ctx, path)
	}

	if am, ok := v.(Appender); ok {
		var sb strings.Builder

		if err := am.AppendJson(ctx, path, &sb); err != nil {
			return "", err
		}

		return sb.String(), nil
	}

	return "", fmt.Errorf("value does not implement Appender or Marshaler")
}

func Unmarshal(ctx MarshalContext, path Path, data string, dest any) error {
	if dest == nil {
		return ctx.AddError(path, fmt.Errorf("cannot unmarshal into nil value"))
	}

	if um, ok := dest.(Unmarshaler); ok {
		return um.UnmarshalJson(ctx, path, data)
	}

	return ctx.AddError(path, fmt.Errorf("value does not implement Unmarshaler"))
}

func (p Path) String() string {
	if len(p) == 0 {
		return ""
	}

	buf := strings.Builder{}

	for idx, item := range p {
		if _, ok := item.(PathKey); ok && idx > 0 {
			buf.WriteByte('.')
		}

		buf.WriteString(item.String())
	}

	return buf.String()
}

func (k PathKey) String() string {
	return string(k)
}

func (i PathIndex) String() string {
	return fmt.Sprintf("[%d]", i)
}

func (PathKey) path()   {}
func (PathIndex) path() {}

var (
	_ PathItem = PathKey("")
	_ PathItem = PathIndex(0)
)
