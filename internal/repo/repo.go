package repo

import (
	"errors"
	"sync"

	"hsebank/internal/domain"
)

var ErrNotFound = errors.New("not found")

// Интерфейсы репозиториев
type BankAccountRepo interface {
	Create(a domain.BankAccount) (domain.BankAccount, error)
	GetAll() []domain.BankAccount
	GetByID(id int64) (domain.BankAccount, error)
	Update(a domain.BankAccount) (domain.BankAccount, error)
	Delete(id int64) error
}

type CategoryRepo interface {
	Create(c domain.Category) (domain.Category, error)
	GetAll() []domain.Category
	GetByID(id int64) (domain.Category, error)
	Update(c domain.Category) (domain.Category, error)
	Delete(id int64) error
}

type OperationRepo interface {
	Create(o domain.Operation) (domain.Operation, error)
	GetAll() []domain.Operation
	GetByID(id int64) (domain.Operation, error)
	Update(o domain.Operation) (domain.Operation, error)
	Delete(id int64) error
}

// общая in-memory store с раздельными счетчиками ID
type MemStore struct {
	mu              sync.Mutex
	nextAccountID   int64
	nextCategoryID  int64
	nextOperationID int64
	accounts        map[int64]domain.BankAccount
	categories      map[int64]domain.Category
	operations      map[int64]domain.Operation
}

func NewInMemory() *MemStore {
	return &MemStore{
		nextAccountID:   1,
		nextCategoryID:  1,
		nextOperationID: 1,
		accounts:        make(map[int64]domain.BankAccount),
		categories:      make(map[int64]domain.Category),
		operations:      make(map[int64]domain.Operation),
	}
}

type bankRepo struct{ s *MemStore }
type categoryRepo struct{ s *MemStore }
type operationRepo struct{ s *MemStore }

// Методы для bankRepo (реализация BankAccountRepo)
func (b *bankRepo) Create(a domain.BankAccount) (domain.BankAccount, error) {
	b.s.mu.Lock()
	defer b.s.mu.Unlock()
	a.ID = b.s.nextAccountID
	b.s.nextAccountID++
	b.s.accounts[a.ID] = a
	return a, nil
}

func (b *bankRepo) GetAll() []domain.BankAccount {
	b.s.mu.Lock()
	defer b.s.mu.Unlock()
	res := make([]domain.BankAccount, 0, len(b.s.accounts))
	for _, v := range b.s.accounts {
		res = append(res, v)
	}
	return res
}

func (b *bankRepo) GetByID(id int64) (domain.BankAccount, error) {
	b.s.mu.Lock()
	defer b.s.mu.Unlock()
	v, ok := b.s.accounts[id]
	if !ok {
		return domain.BankAccount{}, ErrNotFound
	}
	return v, nil
}

func (b *bankRepo) Update(a domain.BankAccount) (domain.BankAccount, error) {
	b.s.mu.Lock()
	defer b.s.mu.Unlock()
	_, ok := b.s.accounts[a.ID]
	if !ok {
		return domain.BankAccount{}, ErrNotFound
	}
	b.s.accounts[a.ID] = a
	return a, nil
}

func (b *bankRepo) Delete(id int64) error {
	b.s.mu.Lock()
	defer b.s.mu.Unlock()
	_, ok := b.s.accounts[id]
	if !ok {
		return ErrNotFound
	}
	delete(b.s.accounts, id)
	return nil
}

// Методы для categoryRepo (реализация CategoryRepo)
func (c *categoryRepo) Create(cat domain.Category) (domain.Category, error) {
	c.s.mu.Lock()
	defer c.s.mu.Unlock()
	cat.ID = c.s.nextCategoryID
	c.s.nextCategoryID++
	c.s.categories[cat.ID] = cat
	return cat, nil
}

func (c *categoryRepo) GetAll() []domain.Category {
	c.s.mu.Lock()
	defer c.s.mu.Unlock()
	res := make([]domain.Category, 0, len(c.s.categories))
	for _, v := range c.s.categories {
		res = append(res, v)
	}
	return res
}

func (c *categoryRepo) GetByID(id int64) (domain.Category, error) {
	c.s.mu.Lock()
	defer c.s.mu.Unlock()
	v, ok := c.s.categories[id]
	if !ok {
		return domain.Category{}, ErrNotFound
	}
	return v, nil
}

func (c *categoryRepo) Update(cat domain.Category) (domain.Category, error) {
	c.s.mu.Lock()
	defer c.s.mu.Unlock()
	_, ok := c.s.categories[cat.ID]
	if !ok {
		return domain.Category{}, ErrNotFound
	}
	c.s.categories[cat.ID] = cat
	return cat, nil
}

func (c *categoryRepo) Delete(id int64) error {
	c.s.mu.Lock()
	defer c.s.mu.Unlock()
	_, ok := c.s.categories[id]
	if !ok {
		return ErrNotFound
	}
	delete(c.s.categories, id)
	return nil
}

// Методы для operationRepo (реализация OperationRepo)
func (o *operationRepo) Create(op domain.Operation) (domain.Operation, error) {
	o.s.mu.Lock()
	defer o.s.mu.Unlock()
	op.ID = o.s.nextOperationID
	o.s.nextOperationID++
	o.s.operations[op.ID] = op
	return op, nil
}

func (o *operationRepo) GetAll() []domain.Operation {
	o.s.mu.Lock()
	defer o.s.mu.Unlock()
	res := make([]domain.Operation, 0, len(o.s.operations))
	for _, v := range o.s.operations {
		res = append(res, v)
	}
	return res
}

func (o *operationRepo) GetByID(id int64) (domain.Operation, error) {
	o.s.mu.Lock()
	defer o.s.mu.Unlock()
	v, ok := o.s.operations[id]
	if !ok {
		return domain.Operation{}, ErrNotFound
	}
	return v, nil
}

func (o *operationRepo) Update(op domain.Operation) (domain.Operation, error) {
	o.s.mu.Lock()
	defer o.s.mu.Unlock()
	_, ok := o.s.operations[op.ID]
	if !ok {
		return domain.Operation{}, ErrNotFound
	}
	o.s.operations[op.ID] = op
	return op, nil
}

func (o *operationRepo) Delete(id int64) error {
	o.s.mu.Lock()
	defer o.s.mu.Unlock()
	_, ok := o.s.operations[id]
	if !ok {
		return ErrNotFound
	}
	delete(o.s.operations, id)
	return nil
}

func (m *MemStore) BankAccountRepo() BankAccountRepo {
	return &bankRepo{m}
}

func (m *MemStore) CategoryRepo() CategoryRepo {
	return &categoryRepo{m}
}

func (m *MemStore) OperationRepo() OperationRepo {
	return &operationRepo{m}
}
