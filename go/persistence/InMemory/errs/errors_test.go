package errs

import (
	"errors"
	"testing"
)

func TestNewErrorDuplicate(t *testing.T) {
	err := NewErrorDuplicate("TestID")

	want := "DUPLICATE: Object with identifier 'TestID' already exists"
	have := err.Error()
	if want != have {
		t.Errorf("Want: %s but got %s", want, have)
	}
}

func TestIsErrDuplicatePositive(t *testing.T) {
	err := NewErrorDuplicate("TestID")

	want := true
	have := IsErrDuplicate(err)
	if want != have {
		t.Errorf("Want: %v but got %v", want, have)
	}
}

func TestIsErrDuplicateNegative(t *testing.T) {
	err := errors.New("TestingError: undefined")

	want := false
	have := IsErrDuplicate(err)
	if want != have {
		t.Errorf("Want: %v but got %v", want, have)
	}
}

func TestNewErrorNotFound(t *testing.T) {
	err := NewErrorNotFound("TestID")

	want := "NOT FOUND: Object with identifier 'TestID' does not exist"
	have := err.Error()
	if want != have {
		t.Errorf("Want: %s but got %s", want, have)
	}
}

func TestIsErrNotFoundPositive(t *testing.T) {
	err := NewErrorNotFound("TestID")

	want := true
	have := IsErrNotFound(err)
	if want != have {
		t.Errorf("Want: %v but got %v", want, have)
	}
}

func TestIsErrNotFoundNegative(t *testing.T) {
	err := errors.New("TestingError: undefined")

	want := false
	have := IsErrNotFound(err)
	if want != have {
		t.Errorf("Want: %v but got %v", want, have)
	}
}
