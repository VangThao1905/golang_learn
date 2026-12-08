package embedding

type Logger struct {
	Prefix string
	Lines  []string
}

// Logf thêm dòng "<Prefix>: <msg>" vào Lines.
func (l *Logger) Logf(msg string) { panic("TODO") }

// Service NHÚNG *Logger (không đặt tên field) nên gọi được s.Logf trực tiếp.
type Service struct {
	*Logger
	Name string
}

// NewService khởi tạo Logger với Prefix = name.
func NewService(name string) *Service { panic("TODO") }

// Run gọi Logf("running") qua promoted method.
func (s *Service) Run() { panic("TODO") }
