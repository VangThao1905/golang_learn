# 3.5 context
**Đọc:** `WithCancel/WithTimeout/WithDeadline`, `ctx.Done()`, `ctx.Err()`, luôn `defer cancel()`; ctx là tham số ĐẦU của mọi hàm I/O; không nhét dữ liệu nghiệp vụ vào `Value`.
**Bài tập:** `SlowOp` tôn trọng huỷ; `Stream` phát số tới khi bị huỷ (không leak).
