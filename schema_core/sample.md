```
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
	UserID    string               `json:"user_id" desc:"用户ID" nullable:"false"`
	Limit     int                  `json:"limit" desc:"查询数量" nullable:"true"`
	Aggregate bool                 `json:"aggregate" desc:"是否聚合" nullable:"false"`
	Filter    Filter               `json:"filter" desc:"查询条件" nullable:"false"`
	Ranges    []TimeRange          `json:"ranges" desc:"多个时间范围" nullable:"true"`
	Matrix    [][]int              `json:"matrix" desc:"二维数组" nullable:"false"`
	Labels    map[string]string    `json:"labels" desc:"标签映射" nullable:"false"`
	RangeMap  map[string]TimeRange `json:"range_map" desc:"命名时间范围" nullable:"true"`
	Internal  string               `json:"-"`
}

```

```json
{
    "type": "object",
    "properties": {
        "user_id": {
            "type": "string",
            "description": "用户ID"
        },
        "limit": {
            "type": ["integer", "null"],
            "description": "查询数量"
        },
        "aggregate": {
            "type": "boolean",
            "description": "是否聚合"
        },
        "filter": {
            "type": "object",
            "description": "查询条件",
            "properties": {
                "model": {
                    "type": ["string", "null"],
                    "description": "模型名称"
                }
            },
            "required": ["model"],
            "additionalProperties": false
        }
    },
    "required": ["user_id", "limit", "aggregate", "filter"],
    "additionalProperties": false
}

object:
{
    "type": "object",
    "description": "查询条件",
    "properties": {
        "model": {
            "type": ["string", "null"],
            "description": "模型名称"
        }
    },
    "required": ["model"],
    "additionalProperties": false
}

array:
{
    "type": ["array", "null"],
    "description": "关键词列表",
    "items": {
        "type": "string"
    }
}
二维array：
{
    "type": "array",
    "description": "二维数组",
    "items": {
        "type": "array",
        "items": {
            "type": "integer"
        }
    }
}

slice struct:
{
    "type": "array",
    "description": "时间范围列表",
    "items": {
        "type": "object",
        "properties": {
            "start_time": {
                "type": "string",
                "description": "起始时间"
            },
            "end_time": {
                "type": "string",
                "description": "结束时间"
            }
        },
        "required": [
            "start_time",
            "end_time"
        ],
        "additionalProperties": false
    }
}

map:
{
    "type": "object",
    "description": "标签映射",
    "additionalProperties": {
        "type": "string"
    }
}

```

```
type JSONSchema struct {
    Type        FieldMeta             `json:"type"`
    Description string                `json:"description"`
    Properties  map[string]JSONSchema `json:"properties,omitempty"`
    Items       *JSONSchema           `json:"items,omitzero"`
    Required    []string              `json:"required,omitempty"`
}
```

```go
package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"reflect"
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
	UserID    string `json:"user_id" desc:"用户ID" nullable:"false"`
	Limit     int    `json:"limit" desc:"查询数量" nullable:"true"`
	Aggregate bool   `json:"aggregate" desc:"是否聚合" nullable:"false"`
	Filter    Filter `json:"filter" desc:"查询条件" nullable:"false"`
	//Ranges    []TimeRange          `json:"ranges" desc:"多个时间范围" nullable:"true"`
	//Matrix    [][]int              `json:"matrix" desc:"二维数组" nullable:"false"`
	//Labels    map[string]string    `json:"labels" desc:"标签映射" nullable:"false"`
	//RangeMap  map[string]TimeRange `json:"range_map" desc:"命名时间范围" nullable:"true"`
	//Internal  string               `json:"-"`
}

func (u UsageTool) MetaData() (map[string]jsontext.Value, error) {
	_, _ = SchemaHandler(u)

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

type SchemaType struct {
	Type     string
	Desc     string
	Nullable bool
}

func (st SchemaType) MarshalJSONTo(enc *jsontext.Encoder) error {
	if st.Type == "" {
		return fmt.Errorf("type is required")
	}

	var typeData any
	if st.Nullable {
		typeData = []string{st.Type, "null"}
	} else {
		typeData = st.Type
	}

	return json.MarshalEncode(enc, typeData)
}

type JSONSchema struct {
	Type        SchemaType            `json:"type"`
	Description string                `json:"description,omitempty"`
	Properties  map[string]JSONSchema `json:"properties,omitempty"`
	Items       *JSONSchema           `json:"items,omitzero"`
	Required    []string              `json:"required,omitempty"`
}

func ExtractTags(meta reflect.StructField) (*SchemaType, error) {
	JSONType, ok := reflectToJSON[meta.Type.Kind()]
	if !ok {
		return nil, fmt.Errorf(`type "%s" is not a JSON schema`, meta.Type.String())
	}

	desc, ok := meta.Tag.Lookup("desc")
	if !ok {
		return nil, fmt.Errorf("json tag 'desc' is required %q", meta.Tag)
	}

	var isNullable bool
	nullable, ok := meta.Tag.Lookup("nullable")
	if ok {
		var err error
		isNullable, err = strconv.ParseBool(nullable)
		if err != nil {
			return nil, err
		}
	}

	return &SchemaType{
		Type:     JSONType,
		Desc:     desc,
		Nullable: isNullable,
	}, nil
}

func StructEU(fieldType reflect.Type) (*JSONSchema, error) {
	return SchemaFunc(fieldType)
}

func SliceEU(fieldType reflect.Type) (*JSONSchema, error) {

}

func SchemaFunc(kind reflect.Type) (*JSONSchema, error) {
	properties := make(map[string]JSONSchema)
	required := make([]string, 0)

	for field := range kind.Fields() {
		name, ok := field.Tag.Lookup("json")
		if !ok {
			return nil, fmt.Errorf("json tag %q is required", field.Tag)
		}

		if name == "-" {
			continue
		}

		name, _, _ = strings.Cut(name, ",")
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("json tag %q is required", field.Tag)
		}

		TagsData, err := ExtractTags(field)
		if err != nil {
			return nil, err
		}

		schema := JSONSchema{
			Type:        *TagsData,
			Description: TagsData.Desc,
		}

		switch field.Type.Kind() {
		case reflect.String, reflect.Bool, reflect.Int, reflect.Int64,
			reflect.Int32, reflect.Int8, reflect.Int16, reflect.Uint,
			reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64:

		case reflect.Struct:
			jsonSchema, err := StructEU(field.Type)
			if err != nil {
				return nil, err
			}

			schema.Properties = jsonSchema.Properties
			schema.Required = jsonSchema.Required

		case reflect.Slice:
			child, err := SliceEU(field.Type)

		default:
			return nil, fmt.Errorf("unsupported type %s", field.Type.Kind())

		}

		if !TagsData.Nullable {
			required = append(required, name)
		}
		properties[name] = schema

	}

	return &JSONSchema{
		Type:       SchemaType{Type: "object"},
		Properties: properties,
		Required:   required,
	}, nil
}

func SchemaHandler(instance LocalTool) (any, error) {
	instanceKind := reflect.TypeOf(instance)
	if instanceKind.Kind() != reflect.Struct {
		return nil, fmt.Errorf("schemaHandler expects struct got %s",
			instanceKind.Kind().String())
	}

	data, err := SchemaFunc(instanceKind)
	if err != nil {
		fmt.Println("schemaHandler:", err)
	}
	dataBytes, err := json.Marshal(*data, jsontext.WithIndent("   "))
	if err != nil {
		fmt.Println("dataBytes:", err)
	}

	fmt.Println(string(dataBytes))

	return nil, nil

}

func main() {
	_, _ = UsageTool{}.MetaData()
}

```

