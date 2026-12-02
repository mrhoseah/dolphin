// Package validation is the public API for validating request data.
package validation

import "github.com/mrhoseah/dolphin/internal/validation"

// ValidateStruct validates a struct using its `validate:"required|email|min:3"`
// field tags. It returns errors keyed by lower-cased field name, or nil when
// the struct is valid.
func ValidateStruct(s interface{}) map[string][]string {
	return validation.ValidateStruct(s)
}
