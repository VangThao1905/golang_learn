package control

import (
	"strconv"
	"strings"
)

// FizzBuzz trả về n phần tử: "Fizz" (chia hết 3), "Buzz" (5), "FizzBuzz" (15), còn lại là số dạng chuỗi.
func FizzBuzz(n int) []string {
	var out []string
	for i := 1; i <= n; i++ {
		if i%15 == 0 {
			out = append(out, "FizzBuzz")
		} else if i%3 == 0 {
			out = append(out, "Fizz")
		} else if i%5 == 0 {
			out = append(out, "Buzz")
		} else {
			out = append(out, strconv.Itoa(i))
		}

	}
	return out
}

// WordCount đếm số lần xuất hiện của mỗi từ (tách theo khoảng trắng, không phân biệt hoa thường).
// Gợi ý: strings.Fields, strings.ToLower, map[string]int.
func WordCount(s string) map[string]int {
	counts := make(map[string]int)

	var tempS string = strings.ToLower(s)
	var items []string = strings.Fields(tempS)

	for _, item := range items {
		counts[item]++
	}
	return counts

}
