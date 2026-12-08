package shapes

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct{ R float64 }
type Rect struct{ W, H float64 }

// TODO: cài Area, Perimeter cho Circle (math.Pi) và Rect.
func (c Circle) Area() float64      { panic("TODO") }
func (c Circle) Perimeter() float64 { panic("TODO") }
func (r Rect) Area() float64        { panic("TODO") }
func (r Rect) Perimeter() float64   { panic("TODO") }

func TotalArea(shapes []Shape) float64 { panic("TODO") }

// Describe dùng type switch: "circle", "rect", hoặc "unknown".
func Describe(s Shape) string { panic("TODO") }
