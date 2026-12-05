package gojson

import "io"

type (
	Writer interface {
		io.Writer
		io.ByteWriter
		io.StringWriter
	}
)

func WriteByte(ctx MarshalContext, path Path, w Writer, b byte) error {
	return ctx.AddError(path, w.WriteByte(b))
}

func WriteString(ctx MarshalContext, path Path, w Writer, s string) error {
	_, err := w.WriteString(s)
	return ctx.AddError(path, err)
}
