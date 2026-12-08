package pointers

func Swap(a, b *int) { panic("TODO") }

func Increment(p *int) { panic("TODO") }

// AppendTo thêm v vào slice mà caller thấy được. Hiểu vì sao cần *[]int.
func AppendTo(s *[]int, v int) { panic("TODO") }

// NewInt trả về pointer tới một int có giá trị v (an toàn: biến thoát lên heap).
func NewInt(v int) *int { panic("TODO") }
