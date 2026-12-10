package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type LocalTool interface {
	MetaData() (map[string]jsontext.Value, error)
}

type TimeRange struct {
	StartTime string `json:"start_time" desc:"起始时间，RFC3339" nullable:"false"`
	EndTime   string `json:"end_time" desc:"结束时间，RFC3339" nullable:"false"`
}

type Filter struct {
	Model    string    `json:"model" desc:"模型名称" nullable:"true"`
	Range    TimeRange `json:"range" desc:"时间范围" nullable:"false"`
	Keywords []string  `json:"keywords" desc:"关键词列表" nullable:"true"`
}

type UsageTool struct {
	Priority  uint8       `json:"priority" desc:"查询优先级" enum:"1, 2, 3, 255" nullable:"true"`
	Ratio     float64     `json:"ratio" desc:"采样比例" enum:"0.1, 0.5, 0.75, 1.0" nullable:"false"`
	UserID    string      `json:"user_id" desc:"用户ID" nullable:"false"`
	Mode      string      `json:"mode" desc:"模型选择" enum:"fast,advanced" nullable:"false"`
	Limit     int         `json:"limit" desc:"查询数量" nullable:"true"`
	Aggregate bool        `json:"aggregate" desc:"是否聚合" nullable:"false"`
	Filter    Filter      `json:"filter" desc:"查询条件" nullable:"false"`
	Ranges    []TimeRange `json:"ranges" desc:"多个时间范围" nullable:"true"`
	Matrix    [][]int     `json:"matrix" desc:"二维数组" nullable:"false"`
	//Labels    map[string]string    `json:"labels" desc:"标签映射" nullable:"false"`
	//RangeMap  map[string]TimeRange `json:"range_map" desc:"命名时间范围" nullable:"true"`
	//Internal  string               `json:"-"`
}

func (u UsageTool) MetaData() (map[string]jsontext.Value, error) {
	schema, err := SchemaHandler(reflect.TypeOf(u))

	if err != nil {
		panic(err)
	}
	dataBytes, err := json.Marshal(schema, jsontext.WithIndent("   "))
	if err != nil {
		panic(err)
	}
	fmt.Println(string(dataBytes))

	return nil, nil
}

var reflectToJSON = map[reflect.Kind]string{
	reflect.String: "string",
	reflect.Bool:   "boolean",

	reflect.Int:    "integer",
	reflect.Int8:   "integer",
	reflect.Int16:  "integer",
	reflect.Int32:  "integer",
	reflect.Int64:  "integer",
	reflect.Uint:   "integer",
	reflect.Uint8:  "integer",
	reflect.Uint16: "integer",
	reflect.Uint32: "integer",
	reflect.Uint64: "integer",

	reflect.Float32: "number",
	reflect.Float64: "number",

	reflect.Struct: "object",
	reflect.Map:    "object",

	reflect.Slice: "array",
	reflect.Array: "array",
}

type FieldMeta struct {
	Type        string
	Name        string
	Nullable    bool
	Description string
}

func (fm FieldMeta) MarshalJSONTo(enc *jsontext.Encoder) error {
	if fm.Type == "" {
		return fmt.Errorf("type is required")
	}

	var typeData any
	if fm.Nullable {
		typeData = []string{fm.Type, "null"}
	} else {
		typeData = fm.Type
	}

	return json.MarshalEncode(enc, typeData)
}

type JSONSchema struct {
	Type        FieldMeta             `json:"type"`
	Description string                `json:"description,omitempty"`
	Enum        []any                 `json:"enum,omitempty"`
	Properties  map[string]JSONSchema `json:"properties,omitempty"`
	Items       *JSONSchema           `json:"items,omitzero"`
	Required    []string              `json:"required,omitempty"`
	Addition    *bool                 `json:"additionalProperties,omitzero"`
}

func ExtractEnum(kind reflect.StructField) ([]any, error) {
	var result []any
	enum, ok := kind.Tag.Lookup("enum")
	if !ok {
		return result, nil
	}

	for e := range strings.SplitSeq(enum, ",") {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}

		var newE any

		switch kind.Type.Kind() {
		case reflect.String:
			newE = e

		case reflect.Int, reflect.Int8, reflect.Int16,
			reflect.Int32, reflect.Int64:
			data, err := strconv.ParseInt(e, 10, kind.Type.Bits())
			if err != nil {
				return nil, err
			}
			newE = data

		case reflect.Uint, reflect.Uint8, reflect.Uint16,
			reflect.Uint32, reflect.Uint64:
			data, err := strconv.ParseUint(e, 10, kind.Type.Bits())
			if err != nil {
				return nil, err
			}
			newE = data

		case reflect.Float32, reflect.Float64:
			data, err := strconv.ParseFloat(e, kind.Type.Bits())
			if math.IsNaN(data) || math.IsInf(data, 0) {
				return nil, fmt.Errorf("invalid enum number %q", e)
			}
			if err != nil {
				return nil, err
			}
			newE = data

		case reflect.Bool:
			data, err := strconv.ParseBool(e)
			if err != nil {
				return nil, err
			}
			newE = data

		default:
			return nil, fmt.Errorf("invalid enum value %s", enum)
		}

		if slices.Contains(result, newE) {
			return nil, fmt.Errorf("duplicate enum value %q", e)
		}

		result = append(result, newE)
	}

	return result, nil
}

func ExtractMeta(field reflect.StructField) (FieldMeta, error) {
	objKey, ok := field.Tag.Lookup("json")
	if !ok {
		return FieldMeta{}, fmt.Errorf("json tag not found in field %q", field.Tag)
	}

	objKey, _, _ = strings.Cut(objKey, ",")
	if strings.TrimSpace(objKey) == "" {
		return FieldMeta{}, fmt.Errorf("json tag not found in field %q", field.Tag)
	}

	if objKey == "-" {
		return FieldMeta{Name: objKey}, nil
	}

	desc, ok := field.Tag.Lookup("desc")
	if !ok {
		return FieldMeta{}, fmt.Errorf("description tag not found in field %q", field.Tag)
	}

	var isNullable bool
	nullable, ok := field.Tag.Lookup("nullable")
	if ok {
		var err error
		isNullable, err = strconv.ParseBool(nullable)
		if err != nil {
			return FieldMeta{}, fmt.Errorf("invalid nullable value %q for field %q", nullable, field.Tag)
		}
	}

	return FieldMeta{
		Name:        objKey,
		Nullable:    isNullable,
		Description: desc,
	}, nil
}

func SliceEU(filedType reflect.Type) (JSONSchema, error) {
	elemType := filedType.Elem()
	schema, err := DispatcherUnit(elemType)
	if err != nil {
		return JSONSchema{}, err
	}

	return JSONSchema{
		Items: &schema,
	}, nil
}

func DispatcherUnit(fieldType reflect.Type) (JSONSchema, error) {
	switch fieldType.Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int64,
		reflect.Int32, reflect.Int8, reflect.Int16, reflect.Uint,
		reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		jsonType, ok := reflectToJSON[fieldType.Kind()]
		if !ok {
			return JSONSchema{}, fmt.Errorf("unsupported type %q", fieldType.Kind())
		}

		return JSONSchema{Type: FieldMeta{Type: jsonType}}, nil

	case reflect.Struct:
		return ExecutionUnit(fieldType)

	case reflect.Slice, reflect.Array:
		schema, err := SliceEU(fieldType)
		if err != nil {
			return JSONSchema{}, err
		}
		schema.Type.Type = "array"
		return schema, nil

	default:
		return JSONSchema{}, fmt.Errorf(
			"unsupported schema type %q (kind: %s)",
			fieldType.String(), fieldType.Kind(),
		)
	}
}

func ExecutionUnit(instanceType reflect.Type) (JSONSchema, error) {
	properties := make(map[string]JSONSchema)
	required := make([]string, 0)

	for field := range instanceType.Fields() {
		fieldMeta, err := ExtractMeta(field)
		if err != nil {
			return JSONSchema{}, err
		}
		if fieldMeta.Name == "-" {
			continue
		}

		enumData, err := ExtractEnum(field)
		if err != nil {
			return JSONSchema{}, err
		}

		if fieldMeta.Nullable && len(enumData) > 0 {
			enumData = append(enumData, nil)
		}

		schema, err := DispatcherUnit(field.Type)
		if err != nil {
			return JSONSchema{}, err
		}

		schema.Description = fieldMeta.Description
		schema.Type.Nullable = fieldMeta.Nullable
		schema.Type.Description = fieldMeta.Description
		schema.Enum = enumData

		properties[fieldMeta.Name] = schema

		required = append(required, fieldMeta.Name)

	}

	return JSONSchema{
		Type: FieldMeta{
			Type: "object",
		},
		Properties: properties,
		Required:   required,
		Addition:   new(false),
	}, nil
}

func SchemaHandler(instanceType reflect.Type) (JSONSchema, error) {
	if instanceType.Kind() != reflect.Struct {
		return JSONSchema{}, fmt.Errorf("expected struct got %s", instanceType.Kind().String())
	}

	schema, err := ExecutionUnit(instanceType)
	if err != nil {
		return JSONSchema{}, err
	}

	return schema, nil

}

func main() {
	_, _ = UsageTool{}.MetaData()
}
