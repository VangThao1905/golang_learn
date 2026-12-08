package goroutines

// FetchAll gọi fetch cho từng url CÙNG LÚC; trả kết quả theo đúng thứ tự urls.
// Nếu fetch lỗi, ghi "ERR" vào vị trí đó.
func FetchAll(urls []string, fetch func(string) (string, error)) []string { panic("TODO") }
