# Capstone: Mini Wallet/E-commerce API
Yêu cầu:
- Auth JWT + RBAC (user, admin)
- Postgres + migration; đặt hàng = trừ kho + trừ ví + tạo order trong 1 transaction (chống oversell, test đồng thời)
- Redis cache sản phẩm + rate limit
- Worker đọc queue xử lý đơn (idempotent)
- slog, `/metrics`, `/healthz`, graceful shutdown
- Docker Compose, GitHub Actions, `go test -race` sạch, docs OpenAPI
Tự đánh giá cuối: dùng `/review` hoặc nhờ Claude review code của bạn.
