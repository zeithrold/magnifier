package mapping

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParseDocument validates source without modifying m. A nil update means
// the document introduced no new fields.
func (m *Mapping) ParseDocument(source json.RawMessage) (*Mapping, error) {
	source = bytes.TrimSpace(source)
	if !json.Valid(source) || source[0] != '{' {
		return nil, errors.New("expected a JSON object")
	}
	base := MappingItem{Properties: m.Properties}
	var delta MappingItem
	if err := parseObject(&base, &delta, source); err != nil {
		return nil, err
	}
	if len(delta.Properties) == 0 {
		return nil, nil
	}
	return &Mapping{Properties: delta.Properties}, nil
}

// Read fields in source order so repeated names see earlier inferences.
func parseObject(base, delta *MappingItem, raw json.RawMessage) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		return err
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		name := key.(string)
		if err := parseField(base, delta, name, value); err != nil {
			return fmt.Errorf("field %q: %w", name, err)
		}
	}
	return nil
}

func parseField(base, delta *MappingItem, name string, value json.RawMessage) error {
	if value[0] == 'n' {
		return nil
	}
	if value[0] == '[' {
		var elements []json.RawMessage
		if err := json.Unmarshal(value, &elements); err != nil {
			return err
		}
		for _, element := range elements {
			if err := parseField(base, delta, name, element); err != nil {
				return err
			}
		}
		return nil
	}

	key, rest, dotted := strings.Cut(name, ".")
	if key == "" {
		return errors.New("empty field name")
	}
	current, added := base.Properties[key], delta.Properties[key]
	known := current
	if known == nil {
		known = added
	}

	if !dotted && value[0] != '{' {
		if known != nil {
			return validateScalar(known.fieldType(), value)
		}
		typ, err := InferType(value)
		if err != nil {
			return err
		}
		if err := validateScalar(typ, value); err != nil {
			return err
		}
		added = &MappingItem{Type: typ}
	} else {
		if known != nil && known.fieldType() != TypeObject {
			return fmt.Errorf("expected %s, got object", known.fieldType())
		}
		if added == nil {
			added = &MappingItem{Type: TypeObject}
		}
		var children MappingItem
		if current != nil {
			children.Properties = current.Properties
		}
		var err error
		if dotted {
			err = parseField(&children, added, rest, value)
		} else {
			err = parseObject(&children, added, value)
		}
		if err != nil {
			return err
		}
	}
	if current == nil || len(added.Properties) > 0 {
		if delta.Properties == nil {
			delta.Properties = make(map[string]*MappingItem)
		}
		delta.Properties[key] = added
	}
	return nil
}

func validateScalar(typ FieldType, value json.RawMessage) error {
	switch typ {
	case TypeText, TypeKeyword:
		return nil
	case TypeLong:
		_, err := ParseLong(value, true)
		return err
	case TypeBoolean:
		switch string(value) {
		case "true", "false", `"true"`, `"false"`, `""`:
			return nil
		}
	case TypeFloat, TypeDouble:
		s := string(value)
		if value[0] == '"' {
			if err := json.Unmarshal(value, &s); err != nil {
				return err
			}
			if s == "" {
				return nil
			}
		}
		bits := 64
		if typ == TypeFloat {
			bits = 32
		}
		n, err := strconv.ParseFloat(s, bits)
		if err == nil && !math.IsInf(n, 0) && !math.IsNaN(n) {
			return nil
		}
	case TypeDate:
		if inferred, err := InferType(value); err == nil && (inferred == TypeDate || inferred == TypeLong) {
			return nil
		}
	}
	return fmt.Errorf("invalid value for type %q", typ)
}
