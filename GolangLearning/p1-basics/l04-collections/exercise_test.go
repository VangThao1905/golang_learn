package collections

import (
	"reflect"
	"testing"
)

func TestStack(t *testing.T) {
	var s Stack
	if _, ok := s.Pop(); ok {
		t.Error("stack rỗng phải ok=false")
	}
	s.Push(1)
	s.Push(2)
	if v, _ := s.Pop(); v != 2 || s.Len() != 1 {
		t.Error("LIFO sai")
	}
}

func TestDedup(t *testing.T) {
	in := []int{3, 1, 3, 2, 1}
	if got := Dedup(in); !reflect.DeepEqual(got, []int{3, 1, 2}) {
		t.Errorf("got %v", got)
	}
	if !reflect.DeepEqual(in, []int{3, 1, 3, 2, 1}) {
		t.Error("không được sửa input")
	}
}

func TestClone(t *testing.T) {
	a := []int{1, 2, 3}
	b := Clone(a)
	b[0] = 99
	if a[0] != 1 || !reflect.DeepEqual(b, []int{99, 2, 3}) {
		t.Error("Clone phải độc lập")
	}
}
