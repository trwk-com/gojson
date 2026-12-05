package gojson

import (
	"net/url"
	"reflect"
	"slices"
	"strings"
	"time"
	"uuid"
)

type (
	Schema struct {
		Schema               String        `json:"$schema,omitempty" yaml:"$schema,omitempty"`
		ID                   String        `json:"$id,omitempty" yaml:"$id,omitempty"`
		Ref                  String        `json:"$ref,omitempty" yaml:"$ref,omitempty"`
		Title                String        `json:"title,omitempty" yaml:"title,omitempty"`
		Description          String        `json:"description,omitempty" yaml:"description,omitempty"`
		AllOf                Schemas       `json:"allOf,omitempty" yaml:"allOf,omitempty"`
		OneOf                Schemas       `json:"oneOf,omitempty" yaml:"oneOf,omitempty"`
		Enum                 []Scalar      `json:"enum,omitempty" yaml:"enum,omitempty"`
		Const                Scalar        `json:"const,omitempty" yaml:"const,omitempty"`
		Type                 Type          `json:"type,omitempty" yaml:"type,omitempty"`
		Minimum              Numeric       `json:"minimum,omitempty" yaml:"minimum,omitempty"`
		ExclMinimum          bool          `json:"exclusiveMinimum,omitempty" yaml:"exclusiveMinimum,omitempty"`
		Maximum              Numeric       `json:"maximum,omitempty" yaml:"maximum,omitempty"`
		ExclMaximum          bool          `json:"exclusiveMaximum,omitempty" yaml:"exclusiveMaximum,omitempty"`
		MultipleOf           Numeric       `json:"multipleOf,omitempty" yaml:"multipleOf,omitempty"`
		Items                *Schema       `json:"items,omitempty" yaml:"items,omitempty"`
		MinItems             Integer       `json:"minItems,omitempty" yaml:"minItems,omitempty"`
		MaxItems             Integer       `json:"maxItems,omitempty" yaml:"maxItems,omitempty"`
		UniqueItems          Boolean       `json:"uniqueItems,omitempty" yaml:"uniqueItems,omitempty"`
		Format               Format        `json:"format,omitempty" yaml:"format,omitempty"`
		MinLength            Integer       `json:"minLength,omitempty" yaml:"minLength,omitempty"`
		MaxLength            Integer       `json:"maxLength,omitempty" yaml:"maxLength,omitempty"`
		Pattern              String        `json:"pattern,omitempty" yaml:"pattern,omitempty"`
		Required             []String      `json:"required,omitempty" yaml:"required,omitempty"`
		Properties           SchemaMap     `json:"properties,omitempty" yaml:"properties,omitempty"`
		AdditionalProperties *BoolOrSchema `json:"additionalProperties,omitempty" yaml:"additionalProperties,omitempty"`
		PatternProperties    SchemaMap     `json:"patternProperties,omitempty" yaml:"patternProperties,omitempty"`
		Definitions          SchemaMap     `json:"definitions,omitempty" yaml:"definitions,omitempty"`
	}

	Type   String
	Format String

	Schemas   []Schema
	SchemaMap map[String]Schema

	BoolOrSchema struct {
		Bool   Boolean
		Schema *Schema
	}
)

const (
	TypeNull   Type = "null"
	TypeObject Type = "object"
)

const (
	Date     Format = "date"
	DateTime Format = "date-time"
	Int32    Format = "int32"
	Int64    Format = "int64"
	Time     Format = "time"
	Uri      Format = "uri"
	UUID     Format = "uuid"
)

// Implemented just for the sake of sorting keys
func (m SchemaMap) MarshalJson(ctx MarshalContext, path Path) (string, error) {
	buf := strings.Builder{}
	buf.WriteByte('{')

	names := make([]String, 0, len(m))

	for name := range m {
		names = append(names, name)
	}

	slices.Sort(names)

	for idx, name := range names {
		if idx > 0 {
			buf.WriteByte(',')
		}

		sch := m[name]

		if err := name.AppendJson(ctx, path, &buf); err != nil {
			return buf.String(), err
		}

		buf.WriteByte(':')

		if err := Append(ctx, path, &buf, sch); err != nil {
			return buf.String(), err
		}
	}

	buf.WriteByte('}')
	return buf.String(), nil
}

func (v BoolOrSchema) MarshalJson(ctx MarshalContext, path Path) (string, error) {
	if v.Schema != nil {
		return Marshal(ctx, path, v.Schema)
	}

	return v.Bool.MarshalJson(ctx, path)
}

func (v *BoolOrSchema) UnmarshalJson(ctx MarshalContext, path Path, data string) error {
	var schema Schema

	if strings.HasPrefix(data, "{") {
		if err := Unmarshal(ctx, path, data, &schema); err != nil {
			return err
		}

		v.Schema = &schema
		return nil
	}

	return v.Bool.UnmarshalJson(ctx, path, data)
}

var (
	timeType reflect.Type = reflect.TypeFor[time.Time]()
	urlType  reflect.Type = reflect.TypeFor[url.URL]()
	uuidType reflect.Type = reflect.TypeFor[uuid.UUID]()
)

var (
	_ Appender    = Schema{}
	_ Marshaler   = Schema{}
	_ Unmarshaler = (*Schema)(nil)
	_ Marshaler   = SchemaMap{}
	_ Marshaler   = BoolOrSchema{}
	_ Unmarshaler = (*BoolOrSchema)(nil)
)
