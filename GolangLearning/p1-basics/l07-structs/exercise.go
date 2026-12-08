package structs

type Account struct {
	Owner   string
	balance int // chữ thường = private trong package
}

func NewAccount(owner string) *Account { panic("TODO") }

// Deposit: chỉ nhận amount > 0, trả true nếu thành công.
func (a *Account) Deposit(amount int) bool { panic("TODO") }

// Withdraw: amount > 0 và không vượt số dư, trả true nếu thành công.
func (a *Account) Withdraw(amount int) bool { panic("TODO") }

// Balance: getter (Go không đặt tên GetBalance).
func (a *Account) Balance() int { panic("TODO") }
