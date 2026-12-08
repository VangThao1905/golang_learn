package errs

import "errors"

var ErrNotFound = errors.New("not found")

type ValidationError struct {
	Field string
	Msg   string
}

// TODO: cài Error() string cho *ValidationError, ví dụ "age: must be >= 0".
func (e *ValidationError) Error() string { panic("TODO") }

var users = map[int]string{1: "An", 2: "Binh"}

// FindUser trả tên; nếu không có, trả lỗi BỌC ErrNotFound kèm id: fmt.Errorf("user %d: %w", ...).
func FindUser(id int) (string, error) { panic("TODO") }

// Validate: age < 0 -> *ValidationError{Field:"age"}; ngược lại nil.
func Validate(age int) error { panic("TODO") }
