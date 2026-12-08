# Phase 7: Nâng cao (làm theo nhu cầu, thứ tự khuyên dùng)

| Bài | Lý thuyết | Làm |
|---|---|---|
| 7.1 Redis | `go-redis/v9`, cache-aside, TTL, invalidation, rate limit (token bucket / `x/time/rate`), distributed lock | Cache `GET /todos/{id}`; rate limit theo IP |
| 7.2 Queue/Job | RabbitMQ/NATS/Kafka; ack/nack, retry + backoff, idempotency key, outbox pattern | Worker xử lý "gửi email" từ queue, retry 3 lần, DLQ |
| 7.3 gRPC | `.proto`, `protoc-gen-go(-grpc)`, unary/stream, interceptor, deadline | Tách `auth` thành service gRPC |
| 7.4 Profiling | `net/http/pprof`, `go tool pprof`, `go test -bench -benchmem`, `GODEBUG=gctrace=1`, escape analysis `-gcflags=-m`, `sync.Pool` | Tạo bottleneck có chủ đích, tìm bằng pprof, sửa, chứng minh bằng benchmark |
| 7.5 Observability | Prometheus (`/metrics`: req count, latency histogram), OpenTelemetry tracing, `/healthz` + `/readyz` | Dashboard Grafana 3 panel |
| 7.6 Kiến trúc | Modular monolith vs microservice, hexagonal vừa đủ, tránh over-abstraction (idiom Go: đơn giản) | Viết ADR 1 trang cho capstone |
