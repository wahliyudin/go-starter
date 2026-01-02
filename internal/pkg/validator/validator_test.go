package validator

import (
    "testing"

    playground "github.com/go-playground/validator/v10"
)

type sample struct {
    Email string `validate:"required,email"`
    Name  string `validate:"required"`
}

func TestFormatValidationErrors(t *testing.T) {
    v := playground.New()
    err := v.Struct(sample{Email: "invalid"})
    if err == nil {
        t.Fatalf("expected validation error")
    }

    fields := FormatValidationErrors(err)
    if fields == nil {
        t.Fatalf("expected formatted errors")
    }

    if fields["email"] != "must be a valid email" {
        t.Fatalf("unexpected email message: %s", fields["email"])
    }
    if fields["name"] != "is required" {
        t.Fatalf("unexpected name message: %s", fields["name"])
    }
}
