package validator

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	phoneRegex = regexp.MustCompile(`^\+?[1-9]\d{1,14}$`)
)

// Required checks if a string is not empty
func Required(value, fieldName string) *ValidationError {
	if strings.TrimSpace(value) == "" {
		return &ValidationError{
			Field:   fieldName,
			Message: "is required",
		}
	}
	return nil
}

// MinLength checks if string length is at least min
func MinLength(value, fieldName string, min int) *ValidationError {
	if utf8.RuneCountInString(value) < min {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("must be at least %d characters", min),
		}
	}
	return nil
}

// MaxLength checks if string length is at most max
func MaxLength(value, fieldName string, max int) *ValidationError {
	if utf8.RuneCountInString(value) > max {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("must be at most %d characters", max),
		}
	}
	return nil
}

// Email validates email format
func Email(value, fieldName string) *ValidationError {
	if value != "" && !emailRegex.MatchString(value) {
		return &ValidationError{
			Field:   fieldName,
			Message: "must be a valid email address",
		}
	}
	return nil
}

// Min checks if a number is at least min
func Min(value int64, fieldName string, min int64) *ValidationError {
	if value < min {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("must be at least %d", min),
		}
	}
	return nil
}

// Max checks if a number is at most max
func Max(value int64, fieldName string, max int64) *ValidationError {
	if value > max {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("must be at most %d", max),
		}
	}
	return nil
}

// OneOf checks if value is in allowed list
func OneOf(value, fieldName string, allowed []string) *ValidationError {
	for _, a := range allowed {
		if value == a {
			return nil
		}
	}
	return &ValidationError{
		Field:   fieldName,
		Message: fmt.Sprintf("must be one of: %s", strings.Join(allowed, ", ")),
	}
}

// GreaterThan checks if a number is greater than min
func GreaterThan(value int64, fieldName string, min int64) *ValidationError {
	if value <= min {
		return &ValidationError{
			Field:   fieldName,
			Message: fmt.Sprintf("must be greater than %d", min),
		}
	}
	return nil
}

// Phone validates phone number format
func Phone(value, fieldName string) *ValidationError {
	if value != "" && !phoneRegex.MatchString(value) {
		return &ValidationError{
			Field:   fieldName,
			Message: "must be a valid phone number",
		}
	}
	return nil
}

// Add adds a validation error if it's not nil
func Add(errs *ValidationErrors, err *ValidationError) {
	if err != nil {
		*errs = append(*errs, *err)
	}
}
