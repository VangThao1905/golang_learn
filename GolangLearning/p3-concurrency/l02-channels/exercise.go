package channels

// Gen phát các số ra channel rồi close.
func Gen(nums ...int) <-chan int { panic("TODO") }

// Square đọc in, phát bình phương ra out, close out khi in đóng.
func Square(in <-chan int) <-chan int { panic("TODO") }

// Sum đọc tới khi channel đóng.
func Sum(in <-chan int) int { panic("TODO") }
