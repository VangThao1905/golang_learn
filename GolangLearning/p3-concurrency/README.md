# Phase 3: Concurrency
Mọi bài chạy với race detector: `go test -race ./p3-concurrency/...`
Mô hình: goroutine rẻ (~2KB), scheduler GMP, giao tiếp bằng channel; mutex khi bảo vệ state.
