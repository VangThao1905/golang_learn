package shapes

import (
	"math"
	"testing"
)

func TestShapes(t *testing.T) {
	c, r := Circle{1}, Rect{2, 3}
	if math.Abs(c.Area()-math.Pi) > 1e-9 || r.Area() != 6 || r.Perimeter() != 10 {
		t.Error("Area/Perimeter sai")
	}
	if got := TotalArea([]Shape{c, r}); math.Abs(got-(math.Pi+6)) > 1e-9 {
		t.Errorf("TotalArea=%v", got)
	}
	if Describe(c) != "circle" || Describe(r) != "rect" || Describe(nil) != "unknown" {
		t.Error("Describe sai")
	}
}
