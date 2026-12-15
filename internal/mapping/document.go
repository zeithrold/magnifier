package mapping

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type ParsedDocument struct {
	Fields        []Field
	MappingUpdate *Mapping // nil when no new fields were introduced
}

// ParseDocument produces typed fields in source order without modifying m.
func (m *Mapping) ParseDocument(source json.RawMessage) (*ParsedDocument, error) {
	source = bytes.TrimSpace(source)
	if !json.Valid(source) || source[0] != '{' {
		return nil, errors.New("expected a JSON object")
	}
	base := MappingItem{Properties: m.Properties}
	var delta MappingItem
	doc := &ParsedDocument{}
	if err := doc.parseObject(&base, &delta, "", source); err != nil {
		return nil, err
	}
	if len(delta.Properties) > 0 {
		doc.MappingUpdate = &Mapping{Properties: delta.Properties}
	}
	return doc, nil
}

// Read fields in source order so repeated names see earlier inferences.
func (doc *ParsedDocument) parseObject(base, delta *MappingItem, prefix string, raw json.RawMessage) error {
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
		if err := doc.parseField(base, delta, prefix+name, name, value); err != nil {
			return fmt.Errorf("field %q: %w", name, err)
		}
	}
	return nil
}

func (doc *ParsedDocument) parseField(base, delta *MappingItem, path, name string, value json.RawMessage) error {
	if value[0] == 'n' {
		return nil
	}
	if value[0] == '[' {
		var elements []json.RawMessage
		if err := json.Unmarshal(value, &elements); err != nil {
			return err
		}
		for _, element := range elements {
			if err := doc.parseField(base, delta, path, name, element); err != nil {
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
		if known == nil {
			typ, err := InferType(value)
			if err != nil {
				return err
			}
			added = &MappingItem{Type: typ}
			known = added
		}
		scalar, err := parseScalar(known.fieldType(), value)
		if err != nil {
			return err
		}
		if scalar != nil {
			doc.Fields = append(doc.Fields, Field{Name: path, Value: scalar})
		}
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
			err = doc.parseField(&children, added, path, rest, value)
		} else {
			err = doc.parseObject(&children, added, path+".", value)
		}
		if err != nil {
			return err
		}
	}
	if added != nil && (current == nil || len(added.Properties) > 0) {
		if delta.Properties == nil {
			delta.Properties = make(map[string]*MappingItem)
		}
		delta.Properties[key] = added
	}
	return nil
}
