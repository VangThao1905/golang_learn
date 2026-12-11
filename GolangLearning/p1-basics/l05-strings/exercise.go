package strs

import "strings"

// Reverse đảo chuỗi theo rune. Reverse("Việt Nam") == "maN tệiV".
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// RuneCount đếm ký tự (không phải byte). Thử cả không dùng utf8.RuneCountInString.
func RuneCount(s string) int {
	//Cach 1
	// return utf8.RuneCountInString(s)

	//Cach2
	count := 0
	for range s {
		count++
	}
	return count
}

// Join nối các chuỗi bằng sep, dùng strings.Builder (không dùng +=, không dùng strings.Join).
func Join(parts []string, sep string) string {
	var b strings.Builder

	for i, p := range parts {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(p)
	}

	return b.String()
}
