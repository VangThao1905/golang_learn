package functions

import "errors"

// Divide trả lỗi (errors.New) khi b == 0.
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by 0")
	}
	return a / b, nil

}

// Sum nhận số lượng tham số bất kỳ.
func Sum(nums ...int) int {
	var sum int = 0
	///Cach 1
	// for i := 0; i < len(nums); i++ {
	// 	sum += nums[i]
	// }

	///Cach 2
	for _, n := range nums {
		sum += n
	}
	return sum
}

// Counter trả về hàm mà mỗi lần gọi trả 1, 2, 3, ... (closure giữ state).
func Counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// Trace append "enter" vào log ngay, và "exit" khi hàm kết thúc (dùng defer), rồi chạy f.
func Trace(log *[]string, f func()) {
	*log = append(*log, "enter")
	defer func() {
		*log = append(*log, "exit")
	}()
	f()
}
