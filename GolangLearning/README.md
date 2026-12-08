# Go Learning (Backend API)

Nền tảng: đã biết Dart/Java/C#/C/C++/OOP/đa luồng. Chỉ học cái Go **khác**.

## Cách học
1. Đọc `README.md` của bài (từ khoá lý thuyết + đề).
2. Mở `exercise.go`, thay `panic("TODO")` bằng code của bạn.
3. `go test ./p1-basics/l01-vars/` tới khi xanh. Dùng `-v` để xem chi tiết, `-race` cho phase 3.
4. Xong bài: tick vào checklist, commit.

Xem tổng thể: `go test ./... 2>&1 | grep -E "^(ok|FAIL)"` (cả `ok` lẫn `FAIL` đều có ý nghĩa: bạn đang ở đâu).
Tài liệu: https://go.dev/tour · https://gobyexample.com · Effective Go · *100 Go Mistakes*.

## Checklist
**Phase 0**: [ ] `go version` chạy, VSCode + extension Go, `go run` Hello World
**Phase 1** (`p1-basics/`, ~2 tuần): [ ] l01 [ ] l02 [ ] l03 [ ] l04 [ ] l05 [ ] l06 [ ] l07 [ ] l08 [ ] l09 [ ] l10 [ ] PROJECT.md
**Phase 2** (`p2-intermediate/`, ~1 tuần): [ ] l01 [ ] l02 [ ] l03 [ ] l04 (tự viết test)
**Phase 3** (`p3-concurrency/`, ~2 tuần): [ ] l01 [ ] l02 [ ] l03 [ ] l04 [ ] l05 [ ] l06 [ ] crawler
**Phase 4** (`p4-http/`, ~1 tuần): [ ] 4.1 [ ] 4.2 [ ] 4.3 [ ] 4.4 [ ] 4.5
**Phase 5** (`p5-database/`, ~1 tuần): [ ] 5.1 [ ] 5.2 [ ] 5.3 [ ] 5.4
**Phase 6** (`p6-production/`, ~2 tuần): [ ] 6.1 [ ] 6.2 [ ] 6.3 [ ] 6.4 [ ] 6.5 [ ] 6.6
**Phase 7** (`p7-advanced/`): [ ] 7.1 [ ] 7.2 [ ] 7.3 [ ] 7.4 [ ] 7.5 [ ] 7.6
**Capstone**: [ ]

## Bảng đối chiếu
| Bạn quen | Go |
|---|---|
| class + kế thừa | struct + embedding + interface |
| `implements` | ngầm định |
| try/catch | `if err != nil` |
| `using`/`finally` | `defer` |
| Thread/Future/async | goroutine + channel + context |
| DI container | constructor + interface |
| pub/NuGet/Maven | `go mod` |

Phase 4+ dùng thư viện ngoài: `go get <pkg>` sẽ thêm vào `go.mod` gốc (đủ dùng cho học tập).
