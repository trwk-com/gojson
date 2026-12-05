package gojson

import (
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
)

type (
	Schemater interface {
		Schema(repo *TypeSchemaRepo) Schema
	}

	TypeSchemaDefs struct {
		typs map[reflect.Type]string
		nams map[string]Schema
	}

	TypeSchemaRepo struct {
		paths map[string]*TypeSchemaDefs
	}
)

func SchemaFor[T any](repo *TypeSchemaRepo, noRef bool) (Schema, error) {
	return SchemaOf(reflect.TypeFor[T](), repo, noRef)
}

func SchemaOf(t reflect.Type, repo *TypeSchemaRepo, noRef bool) (Schema, error) {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if repo != nil && !noRef {
		if ref := repo.RefOf(t); ref != "" {
			return Schema{Ref: String(ref)}, nil
		}
	}

	var inst = reflect.New(t).Elem()
	if sch, ok := inst.Interface().(Schemater); ok {
		return sch.Schema(repo), nil
	}

	switch t {
	case timeType:
		return Schema{
			Type:   TypeString,
			Format: DateTime,
		}, nil
	case urlType:
		return Schema{
			Type:   TypeString,
			Format: Uri,
		}, nil
	case uuidType:
		return Schema{
			Type:   TypeString,
			Format: UUID,
		}, nil
	}

	switch t.Kind() {
	case reflect.Array:
		items, err := SchemaOf(t.Elem(), repo, false)
		if err != nil {
			return Schema{}, err
		}

		return Schema{
			Type:     TypeArray,
			Items:    &items,
			MinItems: uint32(t.Len()),
			MaxItems: uint32(t.Len()),
		}, nil
	case reflect.Bool:
		return Schema{
			Type: TypeBoolean,
		}, nil
	case reflect.Float32:
		return Schema{
			Type:    TypeNumber,
			Minimum: -math.MaxFloat32,
			Maximum: math.MaxFloat32,
		}, nil
	case reflect.Float64:
		return Schema{
			Type:    TypeNumber,
			Minimum: -math.MaxFloat64,
			Maximum: math.MaxFloat64,
		}, nil
	case reflect.Int16:
		return Schema{
			Type:    TypeInteger,
			Minimum: math.MinInt16,
			Maximum: math.MaxInt16,
		}, nil
	case reflect.Int32:
		return Schema{
			Type:    TypeInteger,
			Minimum: math.MinInt32,
			Maximum: math.MaxInt32,
		}, nil
	case reflect.Int64:
		return Schema{
			Type:    TypeInteger,
			Minimum: math.MinInt64,
			Maximum: math.MaxInt64,
		}, nil
	case reflect.Int8:
		return Schema{
			Type:    TypeInteger,
			Minimum: math.MinInt8,
			Maximum: math.MaxInt8,
		}, nil
	case reflect.Map:
		// force the actual schema for the key since reference does not matter; type and pattern do
		key, err := SchemaOf(t.Key(), repo, true)
		if err != nil {
			return Schema{}, err
		}

		item, err := SchemaOf(t.Elem(), repo, false)
		if err != nil {
			return Schema{}, err
		}

		if key.Type != TypeString {
			return Schema{}, fmt.Errorf("map key type must be a string")
		}

		if key.Pattern != "" {
			return Schema{
				Type: TypeObject,
				PatternProperties: SchemaMap{
					key.Pattern: item,
				},
			}, nil
		}

		return Schema{
			Type: TypeObject,
			AdditionalProperties: &BoolOrSchema{
				Schema: &item,
			},
		}, nil
	case reflect.Slice:
		items, err := SchemaOf(t.Elem(), repo, false)
		if err != nil {
			return Schema{}, err
		}

		return Schema{
			Type:  TypeArray,
			Items: &items,
		}, nil
	case reflect.String:
		return Schema{
			Type: TypeString,
		}, nil
	case reflect.Struct:
		var bases []Schema

		res := Schema{
			Type:       TypeObject,
			Properties: make(SchemaMap),
		}

		for fld := range t.Fields() {
			if fld.IsExported() {
				tag := fld.Tag.Get("json")
				tag, opt := strings.CutSuffix(tag, ",omitempty")

				if tag == "-" {
					continue
				}

				if tag == "" && fld.Anonymous {
					base, err := SchemaOf(fld.Type, repo, false)
					if err != nil {
						return Schema{}, err
					}

					bases = append(bases, base)
				} else {
					if tag == "" {
						tag = fld.Name
					}

					if !opt {
						res.Required = append(res.Required, String(tag))
					}

					ftyp, err := SchemaOf(fld.Type, repo, false)
					if err != nil {
						return Schema{}, fmt.Errorf("error reflecting schema of field '%s': %s", fld.Name, err.Error())
					}

					res.Properties[String(tag)] = ftyp
				}
			}
		}

		if len(bases) > 0 {
			return Schema{
				AllOf: append(bases, res),
			}, nil
		}

		return res, nil
	case reflect.Uint16:
		return Schema{
			Type:    TypeInteger,
			Minimum: 0,
			Maximum: math.MaxUint16,
		}, nil
	case reflect.Uint32:
		return Schema{
			Type:    TypeInteger,
			Minimum: 0,
			Maximum: math.MaxUint32,
		}, nil
	case reflect.Uint8:
		return Schema{
			Type:    TypeInteger,
			Minimum: 0,
			Maximum: math.MaxUint8,
		}, nil
	default:
		return Schema{}, fmt.Errorf("cannot map %s to a json schema", t.String())
	}
}

func NewTypeSchemaDefs() TypeSchemaDefs {
	return TypeSchemaDefs{
		typs: make(map[reflect.Type]string),
		nams: make(map[string]Schema),
	}
}

func (d TypeSchemaDefs) Names() []string {
	res := make([]string, 0, len(d.nams))

	for name := range maps.Keys(d.nams) {
		res = append(res, name)
	}

	slices.Sort(res)
	return res
}

func (d TypeSchemaDefs) Name(name string) (Schema, bool) {
	res, ok := d.nams[name]
	return res, ok
}

func (d TypeSchemaDefs) NameOf(t reflect.Type) string {
	return d.typs[t]
}

func (d TypeSchemaDefs) Map() SchemaMap {
	res := make(SchemaMap, len(d.nams))

	for name, sch := range d.nams {
		res[String(name)] = sch
	}

	return res
}

func (d *TypeSchemaDefs) Add(name string, t reflect.Type, repo *TypeSchemaRepo) error {
	// first, register the name to accomodate recursive schemas
	if name == "" {
		return fmt.Errorf("schema reference must not be empty")
	}

	if prev, fnd := d.typs[t]; fnd {
		return fmt.Errorf("type '%s' already declared as '%s'", t.String(), prev)
	}

	if _, fnd := d.nams[name]; fnd {
		return fmt.Errorf("schema '%s' already declared", name)
	}

	d.typs[t] = name

	sch, err := SchemaOf(t, repo, true)
	if err != nil {
		return err
	}

	d.nams[name] = sch
	return nil
}

func NewTypeSchemaRepo() TypeSchemaRepo {
	return TypeSchemaRepo{
		paths: make(map[string]*TypeSchemaDefs),
	}
}

func (r *TypeSchemaRepo) Path(path string) *TypeSchemaDefs {
	return r.paths[path]
}

func (r *TypeSchemaRepo) Ref(ref string) (Schema, bool) {
	for path, defs := range r.paths {
		if name, ok := strings.CutPrefix(ref, path); ok {
			return defs.Name(name)
		}
	}

	return Schema{}, false
}

func (r *TypeSchemaRepo) RefOf(t reflect.Type) string {
	for path, defs := range r.paths {
		if name := defs.NameOf(t); name != "" {
			return fmt.Sprintf("%s/%s", path, name)
		}
	}

	return ""
}

func (r *TypeSchemaRepo) Add(path string, defs *TypeSchemaDefs) error {
	if _, fnd := r.paths[path]; fnd {
		return fmt.Errorf("schema definitions for path '%s' already declared in this context", path)
	}

	r.paths[path] = defs
	return nil
}
