package validation

import "testing"

// Custom messages are user text, not format strings: a '%' must survive.
func TestCustomMessageWithPercentIsPreserved(t *testing.T) {
	msg := "Discount must be under 50% of the price"
	err := NewRequiredRule("discount", msg).Validate("")
	if err == nil || err.Error() != msg {
		t.Fatalf("got %v, want %q", err, msg)
	}
}

func TestRequiredRule(t *testing.T) {
	r := NewRequiredRule("name", "")
	if r.Validate("  ") == nil {
		t.Fatal("blank string should fail")
	}
	if r.Validate("x") != nil {
		t.Fatal("non-empty string should pass")
	}
}
