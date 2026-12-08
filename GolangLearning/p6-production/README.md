# Phase 6: Production-ready
Refactor Todo API (Phase 4+5) thành project hoàn chỉnh.

## 6.1 Cấu trúc
```
cmd/api/main.go        # wiring: config -> db -> repo -> service -> handler -> server
internal/{handler,service,repository,domain,config,middleware}/
migrations/
```
Quy tắc: handler -> service -> repository; interface khai báo Ở NƠI DÙNG (service định nghĩa `UserRepo`); DI thủ công bằng constructor, không framework.

## 6.2 Auth
bcrypt/argon2 hash; `golang-jwt/jwt/v5` access token ngắn + refresh token; middleware lấy user vào context (key kiểu riêng, không dùng string); RBAC cơ bản. Endpoint: register, login, refresh, me. Đừng log password/token.

## 6.3 Logging + lỗi
`log/slog` JSON; request-id xuyên suốt; domain error (`ErrNotFound`, `ErrConflict`...) -> map sang HTTP status ở MỘT chỗ.

## 6.4 API docs
Chọn 1: spec-first (`openapi.yaml` + `oapi-codegen`) hoặc code-first (`swaggo/swag`). Phục vụ docs tại `/docs`.

## 6.5 Test nâng cao
Unit service với fake repo (interface); handler với `httptest`; repository với `testcontainers-go`; `go test -race -cover ./...` >= 70%.

## 6.6 Docker + CI
Dockerfile multi-stage (`golang` -> `gcr.io/distroless/static`), `CGO_ENABLED=0`; `docker-compose.yml` app+db; GitHub Actions: `go vet`, `golangci-lint`, `go test -race`.

## Xong phase khi
`docker compose up` chạy cả hệ thống, đăng ký/đăng nhập/CRUD todo của riêng user, CI xanh.
