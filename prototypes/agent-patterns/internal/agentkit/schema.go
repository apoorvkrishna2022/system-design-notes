package agentkit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
)

// Schema is the small subset of JSON Schema that tool arguments need. It is
// sent to the model as is, and enforced again here, because a model can still
// get arguments wrong.
type Schema struct {
	Type                 string            `json:"type"`
	Description          string            `json:"description,omitempty"`
	Properties           map[string]Schema `json:"properties,omitempty"`
	Required             []string          `json:"required,omitempty"`
	Items                *Schema           `json:"items,omitempty"`
	Enum                 []string          `json:"enum,omitempty"`
	AdditionalProperties *bool             `json:"additionalProperties,omitempty"`
}

// Object describes the arguments of a tool. Unlisted properties are rejected.
func Object(props map[string]Schema, required ...string) Schema {
	no := false
	return Schema{Type: "object", Properties: props, Required: required, AdditionalProperties: &no}
}

// String describes a string.
func String(desc string) Schema { return Schema{Type: "string", Description: desc} }

// Integer describes a whole number.
func Integer(desc string) Schema { return Schema{Type: "integer", Description: desc} }

// Number describes any number.
func Number(desc string) Schema { return Schema{Type: "number", Description: desc} }

// Boolean describes true or false.
func Boolean(desc string) Schema { return Schema{Type: "boolean", Description: desc} }

// Array describes a list of items.
func Array(desc string, items Schema) Schema {
	return Schema{Type: "array", Description: desc, Items: &items}
}

// Enum describes a string limited to the given values.
func Enum(desc string, values ...string) Schema {
	return Schema{Type: "string", Description: desc, Enum: values}
}

// Validate checks raw JSON against the schema. It is also useful for checking
// structured text answers from a model.
func (s Schema) Validate(raw []byte) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber() // keep 3 and 3.5 distinguishable
	var v any
	if err := dec.Decode(&v); err != nil {
		return fmt.Errorf("not valid JSON: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("unexpected data after the JSON value")
	}
	return s.check("args", v)
}

func (s Schema) check(path string, v any) error {
	wrong := func() error { return fmt.Errorf("%s must be of type %s", path, s.Type) }
	switch s.Type {
	case "object":
		obj, ok := v.(map[string]any)
		if !ok {
			return wrong()
		}
		for _, name := range s.Required {
			if _, ok := obj[name]; !ok {
				return fmt.Errorf("%s.%s is required", path, name)
			}
		}
		names := make([]string, 0, len(obj))
		for name := range obj {
			names = append(names, name)
		}
		slices.Sort(names) // report the same error every run
		for _, name := range names {
			p, ok := s.Properties[name]
			if !ok {
				if s.AdditionalProperties != nil && !*s.AdditionalProperties {
					return fmt.Errorf("%s.%s is not an allowed property", path, name)
				}
				continue
			}
			if err := p.check(path+"."+name, obj[name]); err != nil {
				return err
			}
		}
	case "array":
		list, ok := v.([]any)
		if !ok {
			return wrong()
		}
		if s.Items != nil {
			for i, item := range list {
				if err := s.Items.check(path+"["+strconv.Itoa(i)+"]", item); err != nil {
					return err
				}
			}
		}
	case "string":
		str, ok := v.(string)
		if !ok {
			return wrong()
		}
		if len(s.Enum) > 0 && !slices.Contains(s.Enum, str) {
			return fmt.Errorf("%s must be one of %q", path, s.Enum)
		}
	case "integer":
		n, ok := v.(json.Number)
		if !ok {
			return wrong()
		}
		if _, err := strconv.ParseInt(n.String(), 10, 64); err != nil {
			return wrong()
		}
	case "number":
		if _, ok := v.(json.Number); !ok {
			return wrong()
		}
	case "boolean":
		if _, ok := v.(bool); !ok {
			return wrong()
		}
	default:
		return fmt.Errorf("%s: unsupported schema type %q", path, s.Type)
	}
	return nil
}
