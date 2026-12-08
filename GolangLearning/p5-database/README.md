# Phase 5: Database (PostgreSQL qua Docker)
Chuẩn bị: `docker run --name pg -e POSTGRES_PASSWORD=dev -p 5432:5432 -d postgres:16`

## 5.1 database/sql
Lý thuyết: `sql.DB` là POOL (`SetMaxOpenConns/SetMaxIdleConns/SetConnMaxLifetime`), `QueryContext/QueryRowContext/ExecContext`, `rows.Scan`, `defer rows.Close()`, `rows.Err()`, `sql.ErrNoRows`, `sql.NullString`, placeholder `$1` (chống SQL injection, KHÔNG nối chuỗi).
Làm: `UserRepo` CRUD thuần `database/sql` + driver `github.com/jackc/pgx/v5/stdlib`.

## 5.2 sqlc (khuyên dùng) / sqlx / GORM
Làm: viết lại 5.1 bằng `sqlc` (viết `.sql`, sinh Go). Ghi `NOTES.md`: khi nào chọn sqlc vs ORM.

## 5.3 Migration
`golang-migrate` hoặc `goose`: `001_users.up/down.sql`, `002_todos.up/down.sql` (FK, index, `created_at timestamptz`). Chạy up, down, up.

## 5.4 Transaction
Lý thuyết: `BeginTx`, `defer tx.Rollback()`, `Commit`, isolation level, pattern `WithTx(ctx, func(tx) error)`.
Làm: `Transfer(from, to, amount)`: trừ + cộng + ghi lịch sử trong 1 tx. Test đồng thời 100 transfer không làm lệch tổng tiền (gợi ý: `SELECT ... FOR UPDATE`, thứ tự lock cố định để tránh deadlock).

## Mini-project 3: Todo API + Postgres
Gắn phase 4 vào DB thật; integration test dùng DB test riêng hoặc `testcontainers-go`.
