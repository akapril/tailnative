// Package form manages editable text fields and synchronous validation.
package form

import (
	"maps"
	"slices"
)

// Values maps field names to raw input strings.
type Values map[string]string

// Rule returns the first message to display, or "" on success. Each call
// receives a private snapshot of the draft. Keep rules free of side effects.
type Rule func(value string, all Values) string

// Schema lists rules in priority order for each field. Field order is unspecified.
type Schema map[string][]Rule

// Form holds one draft. Use New to construct it and serialize access.
type Form struct {
	schema           Schema
	initial, current Values
	// Presence means the field was edited or submitted. A valid field
	// stays in this map so later edits can invalidate it via another field.
	visible map[string]string
}

// New copies the schema and initial values. A nil rule panics.
func New(schema Schema, initial Values) *Form {
	f := &Form{schema: make(Schema, len(schema))}
	for name, rules := range schema {
		for _, rule := range rules {
			if rule == nil {
				panic("form: nil rule for " + name)
			}
		}
		f.schema[name] = slices.Clone(rules)
	}
	f.Reset(initial)
	return f
}

// Reset replaces the draft and its baseline, hiding all errors.
func (f *Form) Reset(initial Values) {
	f.initial = maps.Clone(initial)
	f.current = make(Values, len(initial))
	maps.Copy(f.current, initial)
	f.visible = make(map[string]string)
}

// Set records the raw value and reveals errors for this field. It rechecks
// all visible fields since custom rules may depend on any value.
func (f *Form) Set(name, value string) {
	f.current[name] = value
	if _, ok := f.schema[name]; ok {
		f.visible[name] = ""
	}
	f.checkVisible()
}

// Value returns the latest input, or "" for an absent field.
func (f *Form) Value(name string) string { return f.current[name] }

// Values returns an independent snapshot of the draft.
func (f *Form) Values() Values { return maps.Clone(f.current) }

// Error returns the first visible message for name, or "".
func (f *Form) Error(name string) string { return f.visible[name] }

// Validate reveals all errors and reports whether every field passed.
func (f *Form) Validate() bool {
	for name := range f.schema {
		f.visible[name] = ""
	}
	return f.checkVisible()
}

func (f *Form) checkVisible() bool {
	valid := true
	for name := range f.visible {
		f.visible[name] = ""
		for _, rule := range f.schema[name] {
			if msg := rule(f.current[name], f.Values()); msg != "" {
				f.visible[name] = msg
				valid = false
				break
			}
		}
	}
	return valid
}

// Dirty reports whether any value differs from its initial value.
// An absent initial field compares equal to an empty string.
func (f *Form) Dirty() bool {
	for name, value := range f.current {
		if f.initial[name] != value {
			return true
		}
	}
	return false
}
