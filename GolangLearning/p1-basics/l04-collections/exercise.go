package collections

import (
	"slices"
)

// Stack LIFO các int. Tự thiết kế field (gợi ý: một slice).
type Stack struct{ items []int }

func (s *Stack) Push(v int) {
	s.items = append(s.items, v)
}

// ok=false khi rỗng
func (s *Stack) Pop() (int, bool) {
	if len(s.items) == 0 {
		return 0, false
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last, true
}

func (s *Stack) Len() int {
	return len(s.items)
}

// Dedup bỏ phần tử trùng, giữ thứ tự xuất hiện đầu tiên. Không sửa slice đầu vào.
func Dedup(s []int) []int {
	seen := map[int]bool{}
	out := make([]int, 0, len(s))

	for _, n := range s {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// Clone trả về bản sao độc lập (không chia sẻ mảng nền). Thử không dùng thư viện, rồi so với slices.Clone.
func Clone(s []int) []int {
	// out := make([]int, len(s))
	// copy(out, s)
	// return out
	return slices.Clone(s)
}
