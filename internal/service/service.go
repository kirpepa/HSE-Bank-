package service

import (
	"errors"

	"hsebank/internal/domain"
	"hsebank/internal/repo"
)

var ErrBalanceMismatch = errors.New("balance mismatch")

type BankService struct {
	repo repo.BankAccountRepo
}

func NewBankService(r repo.BankAccountRepo) *BankService {
	return &BankService{repo: r}
}

func (s *BankService) CreateAccount(a domain.BankAccount) (domain.BankAccount, error) {
	if a.Name == "" {
		a.Name = "Без названия"
	}
	if a.Balance < 0 {
		a.Balance = 0
	}
	return s.repo.Create(a)
}

func (s *BankService) ListAccounts() []domain.BankAccount {
	return s.repo.GetAll()
}

func (s *BankService) UpdateAccount(a domain.BankAccount) (domain.BankAccount, error) {
	return s.repo.Update(a)
}

func (s *BankService) DeleteAccount(id int64) error {
	return s.repo.Delete(id)
}

type CategoryService struct {
	repo func() (repo.CategoryRepo, bool)
}

func NewCategoryService(r func() (repo.CategoryRepo, bool)) *CategoryService {
	return &CategoryService{repo: r}
}

func (s *CategoryService) CreateCategory(c domain.Category) (domain.Category, error) {
	if c.Name == "" {
		c.Name = "Без категории"
	}
	if c.Type != "доход" && c.Type != "расход" {
		c.Type = "расход"
	}
	r, _ := s.repo()
	return r.Create(c)
}

func (s *CategoryService) ListCategories() []domain.Category {
	r, _ := s.repo()
	return r.GetAll()
}

func (s *CategoryService) UpdateCategory(c domain.Category) (domain.Category, error) {
	r, _ := s.repo()
	return r.Update(c)
}

func (s *CategoryService) DeleteCategory(id int64) error {
	r, _ := s.repo()
	return r.Delete(id)
}

type OperationService struct {
	repo     func() (repo.OperationRepo, bool)
	bankRepo repo.BankAccountRepo
}

func NewOperationService(r func() (repo.OperationRepo, bool), b repo.BankAccountRepo) *OperationService {
	return &OperationService{repo: r, bankRepo: b}
}

// Создание операции обновляет баланс счета
func (s *OperationService) CreateOperation(o domain.Operation) (domain.Operation, error) {
	// Валидация
	if o.Type != "доход" && o.Type != "расход" {
		return domain.Operation{}, errors.New("type must be 'доход' or 'расход'")
	}
	if o.Amount <= 0 {
		return domain.Operation{}, errors.New("amount must be positive")
	}
	if o.AccountID == 0 {
		return domain.Operation{}, errors.New("account ID is required")
	}

	// Проверяем существование счета
	_, err := s.bankRepo.GetByID(o.AccountID)
	if err != nil {
		return domain.Operation{}, errors.New("account not found")
	}

	r, _ := s.repo()

	// Обновим баланс на счёте
	acc, err := s.bankRepo.GetByID(o.AccountID)
	if err != nil {
		return domain.Operation{}, err
	}

	if o.Type == "доход" {
		acc.Balance += o.Amount
	} else {
		acc.Balance -= o.Amount
	}

	// Сохраняем операцию
	op, err := r.Create(o)
	if err != nil {
		return domain.Operation{}, err
	}

	// Сохраняем изменённый счёт
	_, err = s.bankRepo.Update(acc)
	if err != nil {
		return domain.Operation{}, ErrBalanceMismatch
	}

	return op, nil
}

func (s *OperationService) ListOperations() []domain.Operation {
	r, _ := s.repo()
	return r.GetAll()
}

// Добавляем метод для получения операции по ID
func (s *OperationService) GetOperation(id int64) (domain.Operation, error) {
	r, _ := s.repo()
	return r.GetByID(id)
}

// Метод UpdateOperation для поддержки изменения баланса
func (s *OperationService) UpdateOperation(o domain.Operation) (domain.Operation, error) {
	// Валидация
	if o.Type != "доход" && o.Type != "расход" {
		return domain.Operation{}, errors.New("type must be 'доход' or 'расход'")
	}
	if o.Amount <= 0 {
		return domain.Operation{}, errors.New("amount must be positive")
	}
	if o.AccountID == 0 {
		return domain.Operation{}, errors.New("account ID is required")
	}

	r, _ := s.repo()

	// Получаем старую операцию для вычисления разницы в балансе
	oldOp, err := r.GetByID(o.ID)
	if err != nil {
		return domain.Operation{}, err
	}

	// Получаем счет
	acc, err := s.bankRepo.GetByID(o.AccountID)
	if err != nil {
		return domain.Operation{}, err
	}

	// Откатываем старую операцию
	if oldOp.Type == "доход" {
		acc.Balance -= oldOp.Amount
	} else {
		acc.Balance += oldOp.Amount
	}

	// Применяем новую операцию
	if o.Type == "доход" {
		acc.Balance += o.Amount
	} else {
		acc.Balance -= o.Amount
	}

	// Сохраняем обновленную операцию
	op, err := r.Update(o)
	if err != nil {
		return domain.Operation{}, err
	}

	// Сохраняем измененный счет
	_, err = s.bankRepo.Update(acc)
	if err != nil {
		return domain.Operation{}, ErrBalanceMismatch
	}

	return op, nil
}

func (s *OperationService) DeleteOperation(id int64) error {
	r, _ := s.repo()
	return r.Delete(id)
}
