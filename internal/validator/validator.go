// File: internal/validator/validator.go

package validator

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator wraps go-playground/validator with custom rules.
type Validator struct {
	validate *validator.Validate
}

// New creates a new Validator with custom rules.
func New() *Validator {
	v := validator.New()

	// Register custom validation tags
	_ = v.RegisterValidation("e164", validateE164)
	_ = v.RegisterValidation("uuid4", validateUUID4)
	_ = v.RegisterValidation("password", validatePassword)
	_ = v.RegisterValidation("role", validateRole)

	// Register custom aliases
	v.RegisterAlias("nohtml", "excludes=<>")

	return &Validator{validate: v}
}

// Validate validates a struct and returns structured errors.
func (v *Validator) Validate(obj interface{}) error {
	err := v.validate.Struct(obj)
	if err == nil {
		return nil
	}

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return fmt.Errorf("validation failed: %w", err)
	}

	var details []ValidationDetail
	for _, fe := range validationErrors {
		details = append(details, ValidationDetail{
			Field:   toSnakeCase(fe.Field()),
			Message: messageForTag(fe.Tag(), fe.Param()),
		})
	}

	return &ValidationError{Details: details}
}

// ValidateVar validates a single variable.
func (v *Validator) ValidateVar(field interface{}, tag string) error {
	return v.validate.Var(field, tag)
}

// ValidationDetail represents a single validation error.
type ValidationDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError represents a collection of validation errors.
type ValidationError struct {
	Details []ValidationDetail
}

func (e *ValidationError) Error() string {
	msgs := make([]string, len(e.Details))
	for i, d := range e.Details {
		msgs[i] = d.Field + ": " + d.Message
	}
	return "validation failed: " + strings.Join(msgs, "; ")
}

// ─── Custom Validation Functions ─────────────────────────────────────────

func validateE164(fl validator.FieldLevel) bool {
	re := regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
	return re.MatchString(fl.Field().String())
}

func validateUUID4(fl validator.FieldLevel) bool {
	re := regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)
	return re.MatchString(fl.Field().String())
}

func validatePassword(fl validator.FieldLevel) bool {
	pwd := fl.Field().String()
	if len(pwd) < 12 || len(pwd) > 128 {
		return false
	}

	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(pwd)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(pwd)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(pwd)
	hasSpecial := regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(pwd)

	return hasUpper && hasLower && hasDigit && hasSpecial
}

func validateRole(fl validator.FieldLevel) bool {
	validRoles := map[string]bool{
		"admin": true, "manager": true, "user": true, "guest": true,
	}
	return validRoles[fl.Field().String()]
}

// ─── Helpers ─────────────────────────────────────────────────────────────

func messageForTag(tag, param string) string {
	switch tag {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("must be at least %s characters", param)
	case "max":
		return fmt.Sprintf("must be at most %s characters", param)
	case "e164":
		return "must be a valid phone number in E.164 format"
	case "uuid4":
		return "must be a valid UUID v4"
	case "password":
		return "must be at least 12 characters with upper, lower, digit, and special character"
	case "role":
		return "must be a valid role (admin, manager, user, guest)"
	case "oneof":
		return fmt.Sprintf("must be one of: %s", param)
	case "url":
		return "must be a valid URL"
	case "gte":
		return fmt.Sprintf("must be greater than or equal to %s", param)
	case "lte":
		return fmt.Sprintf("must be less than or equal to %s", param)
	default:
		return "is invalid"
	}
}

func toSnakeCase(s string) string {
	re := regexp.MustCompile(`([a-z])([A-Z])`)
	snake := re.ReplaceAllString(s, "${1}_${2}")
	return strings.ToLower(snake)
}
