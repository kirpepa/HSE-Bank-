package domain

type BankAccount struct {
	ID      int64
	Name    string
	Balance float64
}

type Category struct {
	ID int64
	// Тип: "доход" или "расход"
	Type string
	Name string
}

type Operation struct {
	ID int64
	// Тип: "доход" или "расход"
	Type        string
	AccountID   int64
	Amount      float64
	Date        string // DD-MM-YYYY
	Description string
	CategoryID  int64
}
