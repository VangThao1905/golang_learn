package mathx

import "testing"

func TestMathx(t *testing.T) {
	if Clamp(5, 0, 3) != 3 || Clamp(-1, 0, 3) != 0 || Clamp(2, 0, 3) != 2 {
		t.Error("Clamp sai")
	}
	if Max(1, 9, 4) != 9 {
		t.Error("Max sai")
	}
}
