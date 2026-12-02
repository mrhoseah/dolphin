package validation

import (
	"reflect"
	"strings"
)

// ValidateStruct validates a struct (or pointer to struct) using its
// `validate:"required|email|..."` field tags. It returns the validation
// errors keyed by lower-cased field name, or nil when the struct is valid.
func ValidateStruct(s interface{}) map[string][]string {
	val := reflect.ValueOf(s)
	for val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return map[string][]string{"_": {"cannot validate a nil value"}}
		}
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return map[string][]string{"_": {"ValidateStruct expects a struct"}}
	}

	data := make(map[string]interface{}, val.NumField())
	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}
		data[strings.ToLower(field.Name)] = val.Field(i).Interface()
	}

	v := NewValidator()
	for field, rules := range ParseRulesFromStruct(val.Interface()) {
		v.AddRules(field, rules...)
	}
	if v.Validate(data) {
		return nil
	}
	return v.GetErrors()
}
