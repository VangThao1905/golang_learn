# Báo cáo tiến độ học Go

**Cập nhật:** 2026-12-11 · **Mục tiêu:** viết API Backend bằng Go · **Lộ trình:** ~10–12 tuần (xem [README.md](README.md))

## Tổng quan

| Phase | Nội dung | Bài xong | Trạng thái |
|---|---|---|---|
| 0 | Setup | 1/1 (Go 1.26.6 đã cài) | ✅ Xong |
| 1 | Ngôn ngữ cốt lõi | 5/10 | 🚧 Đang học |
| 2 | Trung cấp | 0/4 | ⏳ Chưa bắt đầu |
| 3 | Concurrency | 0/6 | ⏳ Chưa bắt đầu |
| 4 | HTTP API | 0/5 | ⏳ Chưa bắt đầu |
| 5 | Database | 0/4 | ⏳ Chưa bắt đầu |
| 6 | Production-ready | 0/6 | ⏳ Chưa bắt đầu |
| 7 | Nâng cao | 0/6 | ⏳ Chưa bắt đầu |
| – | Capstone | 0/1 | ⏳ Chưa bắt đầu |

🎓 Chứng nhận khi xong khoá: [CERTIFICATE.md](CERTIFICATE.md)

Tiến độ tổng: **6/43 bài (~14%)**. Phase 1 đạt 50%.

## Chi tiết từng bài

### Phase 0: Setup

| Bài | Chủ đề | Bài tập | Trạng thái | Ngày xong |
|---|---|---|---|---|
| 0 | Setup | `go version`, VSCode + extension Go, Hello World | ✅ Xong | 2026-12-08 |

### Phase 1: Ngôn ngữ cốt lõi (5/10)

| Bài | Chủ đề | Bài tập | Trạng thái | Ngày xong |
|---|---|---|---|---|
| 1.1 | Biến, kiểu, hằng | `FtoC`, `Weekday` (iota) | ✅ Xong | 2026-12-08 |
| 1.2 | Control flow | `FizzBuzz`, `WordCount` | ✅ Xong | 2026-12-08 |
| 1.3 | Function | `Divide`, `Sum`, `Counter`, `Trace` (defer) | ✅ Xong | 2026-12-11 |
| 1.4 | Array, Slice, Map | `Stack`, `Dedup`, `Clone` | ✅ Xong | 2026-12-11 |
| 1.5 | String, rune, byte | `Reverse` (tiếng Việt), `RuneCount`, `Join` | ✅ Xong | 2026-12-11 |
| 1.6 | Pointer | `Swap`, `Increment`, `AppendTo` | 👉 Bài kế tiếp | – |
| 1.7 | Struct và Method | `Account` | ⏳ Chưa làm | – |
| 1.8 | Interface | `Area/Perimeter`, `TotalArea`, `Describe` | ⏳ Chưa làm | – |
| 1.9 | Error handling | `FindUser`, `Validate` | ⏳ Chưa làm | – |
| 1.10 | Package và module | `mathx.Clamp`, `mathx.Max` | ⏳ Chưa làm | – |
| DA 1 | Dự án: Todo CLI (không tính vào 43 bài) | `p1-basics/todo-cli/` | ⏳ Chưa làm | – |

### Phase 2: Trung cấp

| Bài | Chủ đề | Bài tập | Trạng thái | Ngày xong |
|---|---|---|---|---|
| 2.1 | Composition thay vì Inheritance | `Service` nhúng `Logger` | ⏳ Chưa làm | – |
| 2.2 | Generics | `Map`, `Filter`, `Reduce`, `Set[T]` | ⏳ Chưa làm | – |
| 2.3 | Stdlib thiết yếu | Xử lý dữ liệu qua `io.Reader` | ⏳ Chưa làm | – |
| 2.4 | Testing | Tự viết test table-driven cho `Slugify` + benchmark | ⏳ Chưa làm | – |

### Phase 3: Concurrency

| Bài | Chủ đề | Bài tập | Trạng thái | Ngày xong |
|---|---|---|---|---|
| 3.1 | Goroutine | `FetchAll` gọi song song | ⏳ Chưa làm | – |
| 3.2 | Channel | Pipeline `Gen -> Square -> Sum` | ⏳ Chưa làm | – |
| 3.3 | select | `FirstResult` có timeout | ⏳ Chưa làm | – |
| 3.4 | sync | `SafeCounter`, `Cache` (chạy `-race`) | ⏳ Chưa làm | – |
| 3.5 | context | `SlowOp`, `Stream` không leak | ⏳ Chưa làm | – |
| 3.6 | Pattern + lỗi hay gặp | `WorkerPool` | ⏳ Chưa làm | – |
| DA 3 | Dự án: Concurrent crawler (không tính vào 43 bài) | `p3-concurrency/crawler/` | ⏳ Chưa làm | – |

### Phase 4: HTTP API

| Bài | Chủ đề | Bài tập | Trạng thái | Ngày xong |
|---|---|---|---|---|
| 4.1 | net/http | `todo-api/` in-memory | ⏳ Chưa làm | – |
| 4.2 | Request/Response |  | ⏳ Chưa làm | – |
| 4.3 | Middleware |  | ⏳ Chưa làm | – |
| 4.4 | Router |  | ⏳ Chưa làm | – |
| 4.5 | Config + graceful shutdown |  | ⏳ Chưa làm | – |

### Phase 5: Database

| Bài | Chủ đề | Bài tập | Trạng thái | Ngày xong |
|---|---|---|---|---|
| 5.1 | database/sql |  | ⏳ Chưa làm | – |
| 5.2 | sqlc / sqlx / GORM |  | ⏳ Chưa làm | – |
| 5.3 | Migration |  | ⏳ Chưa làm | – |
| 5.4 | Transaction | Todo API + Postgres | ⏳ Chưa làm | – |

### Phase 6: Production-ready

| Bài | Chủ đề | Bài tập | Trạng thái | Ngày xong |
|---|---|---|---|---|
| 6.1 | Cấu trúc |  | ⏳ Chưa làm | – |
| 6.2 | Auth |  | ⏳ Chưa làm | – |
| 6.3 | Logging + lỗi |  | ⏳ Chưa làm | – |
| 6.4 | API docs |  | ⏳ Chưa làm | – |
| 6.5 | Test nâng cao |  | ⏳ Chưa làm | – |
| 6.6 | Docker + CI |  | ⏳ Chưa làm | – |

### Phase 7: Nâng cao

| Bài | Chủ đề | Bài tập | Trạng thái | Ngày xong |
|---|---|---|---|---|
| 7.1 | Redis | Cache `GET /todos/{id}`, rate limit | ⏳ Chưa làm | – |
| 7.2 | Queue/Job | Worker gửi email, retry 3 lần, DLQ | ⏳ Chưa làm | – |
| 7.3 | gRPC | Tách `auth` thành service gRPC | ⏳ Chưa làm | – |
| 7.4 | Profiling | Tìm bottleneck bằng pprof + benchmark | ⏳ Chưa làm | – |
| 7.5 | Observability | Dashboard Grafana 3 panel | ⏳ Chưa làm | – |
| 7.6 | Kiến trúc | Viết ADR 1 trang cho capstone | ⏳ Chưa làm | – |

### Capstone

| Bài | Chủ đề | Bài tập | Trạng thái | Ngày xong |
|---|---|---|---|---|
| C | Capstone: Mini Wallet/E-commerce API | JWT + RBAC, Postgres, Redis, worker queue | ⏳ Chưa làm | – |

## Đã hoàn thành

### 1.1 Biến, kiểu, hằng (2026-12-08): đạt
- `go test`, `go vet`, `gofmt` đều sạch.
- Nắm: zero value, ép kiểu tường minh, `iota` để mô phỏng enum.
- Lỗi đã gặp và đã sửa:
  - `FtoC` viết `f - 32/(9/5)` sai thứ tự phép tính. Nguyên nhân gốc: `9/5` là chia hai hằng số untyped nên cắt thành `1`. Đúng: `(f - 32) * 5 / 9`.
  - Test gốc chỉ kiểm điểm `f=32` nên không bắt được lỗi. Đã thêm test `FtoC(212)` và round trip.
- Làm thêm ngoài yêu cầu: `Weekday.String()` trả `"Unknown"` khi ngoài khoảng, thay vì panic.

### 1.2 Control flow (2026-12-08): đạt
- `go test`, `go vet`, `gofmt` đều sạch.
- Nắm: `for` 3 dạng, `switch` không điều kiện, `range`, `map` với zero value (`counts[w]++`), `strconv.Itoa`.
- Lỗi đã gặp và đã sửa:
  - `FizzBuzz` lặp `i` từ 0 đến n-1 thay vì 1 đến n, nên phần tử đầu ra `"FizzBuzz"` (0 chia hết cho 15).
  - Viết các `if` rời nhau thay vì `else if`, nên số 3 ra cả `"Fizz"` lẫn `"3"`, số 15 bị thêm nhiều lần.
  - Để thân hàm rỗng làm package không build được (`missing return`).

### 1.3 Function (2026-12-11): đạt
- `go test`, `go vet`, `gofmt` đều sạch.
- Nắm: trả nhiều giá trị `(T, error)`, variadic (`nums ...int`, `xs...`), closure giữ state (mỗi lần gọi `Counter()` có biến riêng), `defer` + `*log = append(*log, ...)`.
- Điểm đã sửa theo review: bỏ `else` sau `return` (early return), message lỗi viết thường (`"cannot divide by 0"`).

### 1.4 Array, Slice, Map (2026-12-11): đạt
- `go test`, `go vet`, `gofmt` đều sạch.
- Nắm: slice = (ptr, len, cap), `make` + `copy` để tạo bản sao độc lập (`b := a` vẫn chia sẻ mảng nền), `map[int]bool` làm tập "đã thấy", stack bằng slice (`s.items[:len-1]`), `slices.Clone`.
- Lỗi đã gặp và đã sửa:
  - Gõ sai cú pháp `for _,n;+range s{` và `append((s.items,v))` (thừa ngoặc), làm package không build.
  - Để thân hàm rỗng (`missing return`), giống lỗi ở bài 1.2.
  - Comment `// ok=false` đặt nhầm trên `Len` thay vì `Pop`.
- Làm thêm: `make([]int, 0, len(s))` ở `Dedup` để cấp phát sẵn dung lượng.

### 1.5 String, rune, byte (2026-12-11): đạt
- `go test`, `go vet`, `gofmt` đều sạch.
- Nắm: `string` là byte UTF-8 (`len("Việt")` = 6), `[]rune(s)` để thao tác theo ký tự, `for range s` duyệt theo rune, `strings.Builder` thay cho `+=`.
- Lỗi đã gặp và đã sửa:
  - Gõ sai `[]rane`, vòng `for` dùng `,` thay `;`, và `return string(s)` thay vì `string(r)` nên chuỗi không bị đảo.
  - `Join` ban đầu ghi chuỗi cứng (`"go"`, `","`) mà không dùng tham số `parts`, `sep`.

## Điểm cần nhớ (rút ra từ bài đã làm)
1. Hằng số untyped chia nhau cho ra số nguyên nếu **cả hai vế đều là hằng**. Chỉ khi dính vào biến `float64` thì mới tính float.
2. Test pass chưa chắc code đúng: luôn thử thêm một điểm dữ liệu thứ hai.
3. `panic` dành cho lỗi lập trình, không phải lỗi nghiệp vụ. Sẽ học kỹ ở bài 1.9.
4. Chuỗi các nhánh loại trừ nhau phải nối bằng `else if` (hoặc `switch`), và nhánh cụ thể nhất (chia hết 15) đặt trước.
5. Go không nội suy biến trong chuỗi (`"$i"` sai): dùng `strconv.Itoa` hoặc `fmt.Sprintf`. Không dùng `string(i)` để đổi số sang chuỗi.
6. Khi nhánh `if` đã `return` thì không cần `else`. Message lỗi Go viết thường, không dấu chấm câu.
7. `append` có thể tạo slice mới, nên qua con trỏ phải gán lại: `*log = append(*log, x)`. `defer` vẫn chạy khi hàm panic.
8. `b := a` với slice chỉ chép (ptr, len, cap), không chép dữ liệu. Muốn bản sao độc lập thì `make` + `copy` hoặc `slices.Clone`.
9. `v, ok := m[k]` để phân biệt key không có với giá trị zero. Method đổi state phải dùng receiver con trỏ (`*Stack`).
10. Đảo/đếm chuỗi phải theo rune, không theo byte, nếu không tiếng Việt có dấu bị hỏng. `[]rune(s)` rồi `string(r)` để đổi qua lại.
11. Chuỗi bất biến nên nối nhiều lần dùng `strings.Builder`, không dùng `+=`. Ghi dấu phân cách trước phần tử (trừ phần tử đầu) để không thừa ở cuối.

## Việc tiếp theo
1. **1.6** (`p1-basics/l06-pointers/`): pointer.
2. Sau đó lần lượt 1.7 → 1.10, rồi `p1-basics/PROJECT.md` (Todo CLI).
3. Mốc gần: xong Phase 1 trước khi sang Phase 2 (dự kiến sau ~2 tuần học).

## Cách tự kiểm tra tiến độ
```bash
go test ./... 2>&1 | grep -E "^(ok|FAIL)\s"
```
Lưu ý: `p2-intermediate/l04-testing` báo `ok` nhưng **chưa làm**, vì bài này yêu cầu bạn tự viết test và hiện test đang rỗng (`no tests to run`).

## Ghi chú
- Chưa có điểm yếu rõ ràng ngoài bẫy hằng số untyped ở trên; mẫu số liệu còn quá ít (1 bài).
- Cập nhật file này sau mỗi bài hoặc mỗi phase. Có thể nhờ Claude review code rồi cập nhật giúp.
