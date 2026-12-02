package validation

import "testing"

type signup struct {
	Name  string `validate:"required"`
	Email string `validate:"required|email"`
}

func TestValidateStruct(t *testing.T) {
	if errs := ValidateStruct(signup{Name: "Ada", Email: "ada@example.com"}); errs != nil {
		t.Fatalf("valid struct rejected: %v", errs)
	}
	errs := ValidateStruct(&signup{Email: "nope"})
	if len(errs["name"]) == 0 || len(errs["email"]) == 0 {
		t.Fatalf("expected name and email errors, got %v", errs)
	}
	if ValidateStruct(42) == nil {
		t.Fatal("non-struct should be rejected")
	}
}

// ValidationManager.ValidateStruct used to accept every struct unchecked.
func TestValidationManagerValidatesStructs(t *testing.T) {
	vm := NewValidationManager(nil)
	if err := vm.ValidateStruct(signup{}); err == nil {
		t.Fatal("empty struct should fail validation")
	}
}
