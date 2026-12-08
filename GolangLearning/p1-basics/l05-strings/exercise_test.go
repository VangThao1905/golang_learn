package strs

import "testing"

func TestReverse(t *testing.T) {
	if got := Reverse("Việt Nam"); got != "maN tệiV" {
		t.Errorf("got %q", got)
	}
}

func TestRuneCount(t *testing.T) {
	if RuneCount("Việt") != 4 || RuneCount("") != 0 {
		t.Error("RuneCount sai")
	}
}

func TestJoin(t *testing.T) {
	if Join([]string{"a", "b", "c"}, "-") != "a-b-c" || Join(nil, ",") != "" {
		t.Error("Join sai")
	}
}
