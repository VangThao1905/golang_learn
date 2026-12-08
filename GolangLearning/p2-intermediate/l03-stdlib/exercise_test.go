package stdlib

import (
	"strings"
	"testing"
)

func TestCountLines(t *testing.T) {
	if n, err := CountLines(strings.NewReader("a\nb\nc")); err != nil || n != 3 {
		t.Errorf("n=%d err=%v", n, err)
	}
}

func TestTodosRoundTrip(t *testing.T) {
	in := `[{"id":1,"text":"learn","done":true},{"id":2,"text":"rest"}]`
	todos, err := ParseTodos(strings.NewReader(in))
	if err != nil || len(todos) != 2 || !todos[0].Done {
		t.Fatalf("todos=%v err=%v", todos, err)
	}
	var sb strings.Builder
	if err := WriteTodos(&sb, todos); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sb.String(), `"done": false`) {
		t.Error("omitempty chưa hoạt động")
	}
	if _, err := ParseTodos(strings.NewReader("{bad")); err == nil {
		t.Error("JSON hỏng phải trả lỗi")
	}
}
