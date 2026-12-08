# Mini-project 3: Concurrent crawler
`p3-concurrency/crawler/`: nhận danh sách URL (hoặc crawl `httptest.Server` giả), giới hạn N request đồng thời, timeout mỗi request qua context, Ctrl+C huỷ gọn (`signal.NotifyContext`), in kết quả theo thứ tự. `go test -race` phải sạch.
