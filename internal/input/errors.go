package input

import (
	"errors"
	"fmt"
)

// ValidationError describes a single invalid scenario field. The Field
// name matches the JSON key so the CLI can print a self-explanatory
// message that an operator can map back to the file they edited.
type ValidationError struct {
	// Field is the JSON key that failed validation.
	Field string
	// Message describes the violation without repeating the key.
	Message string
}

// Error renders the field error in the form "field: message".
func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// IsValidationError reports whether the error chain contains a
// ValidationError. Callers use it to distinguish scenario problems from
// file system or JSON syntax problems.
func IsValidationError(err error) bool {
	var ve *ValidationError
	return errors.As(err, &ve)
}

// AsValidationError extracts the first ValidationError from the error
// chain. It returns the zero value and false when none is present.
func AsValidationError(err error) (*ValidationError, bool) {
	var ve *ValidationError
	if errors.As(err, &ve) {
		return ve, true
	}
	return nil, false
}
