package vars

var weekdayNames = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

// CtoF đổi độ C sang độ F: F = C*9/5 + 32
func CtoF(c float64) float64 {
	return c*9/5 + 32
}

// FtoC đổi độ F sang độ C.
func FtoC(f float64) float64 { return (f - 32) * 5 / 9 }

type Weekday int

const (
	Sunday Weekday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

// String trả về tên ngày ("Sunday", ...). Gợi ý: array/slice tên, tra theo index.
func (d Weekday) String() string {
	if d < 0 || int(d) >= len(weekdayNames) {
		return "Unknown"
	}
	return weekdayNames[d]
}
