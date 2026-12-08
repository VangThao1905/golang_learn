# Phase 4: HTTP API (tự tạo project trong thư mục này: `go mod` dùng chung root, hoặc `go mod init` riêng)
Phase này không có test sẵn: bạn tự viết handler VÀ test bằng `httptest`.

## 4.1 net/http  — `todo-api/` in-memory
Lý thuyết: `Handler`, `HandlerFunc`, `ServeMux` (Go 1.22: `mux.HandleFunc("GET /todos/{id}", ...)`, `r.PathValue("id")`), `http.Server{ReadTimeout,WriteTimeout,IdleTimeout}`.
Làm: CRUD `/todos` lưu map + mutex. Tiêu chí: mỗi endpoint có test `httptest.NewRecorder`.

## 4.2 Request/Response
Làm: helper `writeJSON(w, status, v)`, `readJSON(r, &dst)` (giới hạn body bằng `http.MaxBytesReader`, từ chối field lạ `DisallowUnknownFields`). Lỗi thống nhất `{"error":{"code":"...","message":"..."}}`. Validate input (tự viết, sau đó thử `go-playground/validator`).

## 4.3 Middleware
Làm 4 cái: `Logging` (method, path, status, latency), `Recover` (panic -> 500), `RequestID` (header + context), `Timeout` (`http.TimeoutHandler` hoặc ctx). Chuỗi: `Chain(h, mws...)`.

## 4.4 Router
Port 4.1 sang `github.com/go-chi/chi/v5`; so sánh với stdlib; ghi nhận xét 5 dòng trong `NOTES.md`.

## 4.5 Config + graceful shutdown
Config từ env (`os.Getenv` + default, fail-fast nếu thiếu). `signal.NotifyContext(SIGINT, SIGTERM)` -> `srv.Shutdown(ctx 10s)`. Kiểm: request đang chạy được hoàn tất trước khi thoát.

## Xong phase khi
`go test -race ./...` sạch; `curl` đủ CRUD; Ctrl+C không cắt request dở.
