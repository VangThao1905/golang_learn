package collections

// Stack LIFO các int. Tự thiết kế field (gợi ý: một slice).
type Stack struct{}

func (s *Stack) Push(v int)       { panic("TODO") }
func (s *Stack) Pop() (int, bool) { panic("TODO") } // ok=false khi rỗng
func (s *Stack) Len() int         { panic("TODO") }

// Dedup bỏ phần tử trùng, giữ thứ tự xuất hiện đầu tiên. Không sửa slice đầu vào.
func Dedup(s []int) []int { panic("TODO") }

// Clone trả về bản sao độc lập (không chia sẻ mảng nền). Thử không dùng thư viện, rồi so với slices.Clone.
func Clone(s []int) []int { panic("TODO") }
