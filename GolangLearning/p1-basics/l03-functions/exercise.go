package functions

// Divide trả lỗi (errors.New) khi b == 0.
func Divide(a, b float64) (float64, error) { panic("TODO") }

// Sum nhận số lượng tham số bất kỳ.
func Sum(nums ...int) int { panic("TODO") }

// Counter trả về hàm mà mỗi lần gọi trả 1, 2, 3, ... (closure giữ state).
func Counter() func() int { panic("TODO") }

// Trace append "enter" vào log ngay, và "exit" khi hàm kết thúc (dùng defer), rồi chạy f.
func Trace(log *[]string, f func()) { panic("TODO") }
