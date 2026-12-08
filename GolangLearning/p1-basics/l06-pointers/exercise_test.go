package pointers

import "testing"

func TestPointers(t *testing.T) {
	a, b := 1, 2
	Swap(&a, &b)
	if a != 2 || b != 1 {
		t.Error("Swap sai")
	}
	Increment(&a)
	if a != 3 {
		t.Error("Increment sai")
	}
	var s []int
	AppendTo(&s, 7)
	if len(s) != 1 || s[0] != 7 {
		t.Error("AppendTo sai")
	}
	if p := NewInt(5); p == nil || *p != 5 {
		t.Error("NewInt sai")
	}
}
