package mapping

import (
	"errors"
	"fmt"
	"strings"
)

var ErrTypeConflict = errors.New("cannot change field type")

// Merge applies a parsed update. Check all paths before changing the tree,
// since another update may have introduced a conflicting type.
func (m *Mapping) Merge(update *Mapping) error {
	if update == nil {
		return nil
	}
	if err := checkMerge(m.Properties, update.Properties); err != nil {
		return err
	}
	mergeProperties(&m.Properties, update.Properties)
	return nil
}

func (item *MappingItem) fieldType() FieldType {
	if item.Type == "" && item.Properties != nil {
		return TypeObject
	}
	return item.Type
}

func checkMerge(base, delta map[string]*MappingItem) error {
	for key, added := range delta {
		if strings.TrimSpace(key) == "" || strings.Contains(key, ".") {
			return fmt.Errorf("invalid field name %q: use nested properties for object paths", key)
		}
		if added == nil || !added.fieldType().Valid() || (added.fieldType() != TypeObject && added.Properties != nil) {
			return fmt.Errorf("invalid mapping for field %q", key)
		}
		var children map[string]*MappingItem
		if current := base[key]; current != nil {
			if current.fieldType() != added.fieldType() {
				return fmt.Errorf("field %q: %w from %s to %s", key, ErrTypeConflict, current.fieldType(), added.fieldType())
			}
			children = current.Properties
		}
		if err := checkMerge(children, added.Properties); err != nil {
			return fmt.Errorf("field %q: %w", key, err)
		}
	}
	return nil
}

func mergeProperties(base *map[string]*MappingItem, delta map[string]*MappingItem) {
	for key, added := range delta {
		current := (*base)[key]
		if current == nil {
			if *base == nil {
				*base = make(map[string]*MappingItem)
			}
			current = &MappingItem{Type: added.fieldType()}
			(*base)[key] = current
		}
		mergeProperties(&current.Properties, added.Properties)
	}
}
