package errs

import (
	"fmt"
	"strings"
)

func NewErrorDuplicate(identifier string) error {
	return fmt.Errorf("DUPLICATE: Object with identifier '%s' already exists", identifier)
}

func IsErrDuplicate(err error) bool {
	return strings.HasPrefix(err.Error(), "DUPLICATE")
}

func NewErrorNotFound(identifier string) error {
	return fmt.Errorf("NOT FOUND: Object with identifier '%s' does not exist", identifier)
}

func IsErrNotFound(err error) bool {
	return strings.HasPrefix(err.Error(), "NOT FOUND")
}
