package channels

import "testing"

func TestPipeline(t *testing.T) {
	if got := Sum(Square(Gen(1, 2, 3, 4))); got != 30 {
		t.Errorf("got %d", got)
	}
	if got := Sum(Square(Gen())); got != 0 {
		t.Errorf("rỗng: got %d", got)
	}
}
