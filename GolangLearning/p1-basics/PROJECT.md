# Mini-project 1: Todo CLI
Tự tạo `p1-basics/todo-cli/main.go`. Lệnh: `add <text>`, `list`, `done <id>`, `rm <id>`. Lưu `todos.json`.
Yêu cầu: struct + slice + map, `encoding/json`, `os.Args` hoặc `flag`, lỗi bọc `%w`, 1 file test table-driven cho logic (tách khỏi main).
Tiêu chí xong: `go vet` sạch, `go test` pass, không panic khi file không tồn tại hoặc JSON hỏng.
