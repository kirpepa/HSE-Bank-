package domain

// ExportData структура для экспорта/импорта всех данных
type ExportData struct {
	Accounts   []BankAccount `json:"accounts"`
	Categories []Category    `json:"categories"`
	Operations []Operation   `json:"operations"`
}
