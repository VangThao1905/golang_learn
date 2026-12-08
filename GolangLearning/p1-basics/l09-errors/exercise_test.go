package errs

import (
	"errors"
	"testing"
)

func TestFindUser(t *testing.T) {
	if n, err := FindUser(1); err != nil || n != "An" {
		t.Errorf("got %v %v", n, err)
	}
	_, err := FindUser(9)
	if !errors.Is(err, ErrNotFound) || err == ErrNotFound {
		t.Errorf("phải là lỗi bọc ErrNotFound, got %v", err)
	}
}

func TestValidate(t *testing.T) {
	if Validate(10) != nil {
		t.Error("age hợp lệ phải nil")
	}
	var ve *ValidationError
	if err := Validate(-1); !errors.As(err, &ve) || ve.Field != "age" {
		t.Errorf("got %v", err)
	}
}
