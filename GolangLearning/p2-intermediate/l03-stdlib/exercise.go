package stdlib

import "io"

// CountLines đếm số dòng từ r (bufio.Scanner).
func CountLines(r io.Reader) (int, error) { panic("TODO") }

type Todo struct {
	ID   int    // JSON: "id"
	Text string // JSON: "text"
	Done bool   // JSON: "done,omitempty"
}

// ParseTodos giải mã mảng JSON từ r (json.NewDecoder).
func ParseTodos(r io.Reader) ([]Todo, error) { panic("TODO") }

// WriteTodos ghi JSON (indent 2 khoảng trắng) ra w.
func WriteTodos(w io.Writer, todos []Todo) error { panic("TODO") }
