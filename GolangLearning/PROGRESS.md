# Báo cáo tiến độ học Go

**Cập nhật:** 2026-12-08 · **Mục tiêu:** viết API Backend bằng Go · **Lộ trình:** ~10–12 tuần (xem [README.md](README.md))

## Tổng quan

| Phase | Nội dung | Bài xong | Trạng thái |
|---|---|---|---|
| 0 | Setup | 1/1 (Go 1.26.6 đã cài) | ✅ Xong |
| 1 | Ngôn ngữ cốt lõi | 2/10 | 🚧 Đang học |
| 2 | Trung cấp | 0/4 | ⏳ Chưa bắt đầu |
| 3 | Concurrency | 0/6 | ⏳ Chưa bắt đầu |
| 4 | HTTP API | 0/5 | ⏳ Chưa bắt đầu |
| 5 | Database | 0/4 | ⏳ Chưa bắt đầu |
| 6 | Production-ready | 0/6 | ⏳ Chưa bắt đầu |
| 7 | Nâng cao | 0/6 | ⏳ Chưa bắt đầu |
| – | Capstone | 0/1 | ⏳ Chưa bắt đầu |

🎓 Chứng nhận khi xong khoá: [CERTIFICATE.md](CERTIFICATE.md)

Tiến độ tổng: **3/43 bài (~7%)**. Phase 1 đạt 20%.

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

## Điểm cần nhớ (rút ra từ bài đã làm)
1. Hằng số untyped chia nhau cho ra số nguyên nếu **cả hai vế đều là hằng**. Chỉ khi dính vào biến `float64` thì mới tính float.
2. Test pass chưa chắc code đúng: luôn thử thêm một điểm dữ liệu thứ hai.
3. `panic` dành cho lỗi lập trình, không phải lỗi nghiệp vụ. Sẽ học kỹ ở bài 1.9.
4. Chuỗi các nhánh loại trừ nhau phải nối bằng `else if` (hoặc `switch`), và nhánh cụ thể nhất (chia hết 15) đặt trước.
5. Go không nội suy biến trong chuỗi (`"$i"` sai): dùng `strconv.Itoa` hoặc `fmt.Sprintf`. Không dùng `string(i)` để đổi số sang chuỗi.

## Việc tiếp theo
1. **1.3** (`p1-basics/l03-functions/`): hàm.
2. Sau đó lần lượt 1.4 → 1.10, rồi `p1-basics/PROJECT.md` (Todo CLI).
3. Mốc gần: xong Phase 1 trước khi sang Phase 2 (dự kiến sau ~2 tuần học).

## Cách tự kiểm tra tiến độ
```bash
go test ./... 2>&1 | grep -E "^(ok|FAIL)\s"
```
Lưu ý: `p2-intermediate/l04-testing` báo `ok` nhưng **chưa làm**, vì bài này yêu cầu bạn tự viết test và hiện test đang rỗng (`no tests to run`).

## Ghi chú
- Chưa có điểm yếu rõ ràng ngoài bẫy hằng số untyped ở trên; mẫu số liệu còn quá ít (1 bài).
- Cập nhật file này sau mỗi bài hoặc mỗi phase. Có thể nhờ Claude review code rồi cập nhật giúp.
