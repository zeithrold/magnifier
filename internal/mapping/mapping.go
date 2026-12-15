package mapping

import "strings"

type FieldType string

const (
	TypeObject  FieldType = "object"
	TypeText    FieldType = "text"
	TypeKeyword FieldType = "keyword"
	TypeLong    FieldType = "long"
	TypeFloat   FieldType = "float"
	TypeDouble  FieldType = "double"
	TypeBoolean FieldType = "boolean"
	TypeDate    FieldType = "date"
)

func (t FieldType) Valid() bool {
	switch t {
	case TypeObject, TypeText, TypeKeyword, TypeLong, TypeFloat, TypeDouble, TypeBoolean, TypeDate:
		return true
	default:
		return false
	}
}

type Mapping struct {
	Properties map[string]*MappingItem `json:"properties,omitempty"`
}

type MappingItem struct {
	Type       FieldType               `json:"type,omitempty"`
	Properties map[string]*MappingItem `json:"properties,omitempty"`
}

// Lookup follows a dot-separated field path through the mapping tree.
func (m *Mapping) Lookup(path string) (*MappingItem, bool) {
	properties := m.Properties
	for {
		name, rest, more := strings.Cut(path, ".")
		item := properties[name]
		if name == "" || item == nil {
			return nil, false
		}
		if !more {
			return item, true
		}
		properties = item.Properties
		path = rest
	}
}

// Clone copies the entire mapping tree.
func (m *Mapping) Clone() *Mapping {
	var snapshot Mapping
	mergeProperties(&snapshot.Properties, m.Properties)
	return &snapshot
}
