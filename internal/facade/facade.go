package facade

import (
	"hsebank/internal/domain"
	"hsebank/internal/importer"
	"hsebank/internal/repo"
	"hsebank/internal/service"
)

// Facade объединяет репозитории и сервисы, предоставляет простые методы для CLI.
type Facade struct {
	BankSvc *service.BankService
	CatSvc  *service.CategoryService
	OpSvc   *service.OperationService

	store *repo.MemStore
}

func NewFacade() *Facade {
	store := repo.NewInMemory()
	bankRepo := store.BankAccountRepo()
	catRepo := store.CategoryRepo()
	opRepo := store.OperationRepo()

	// Создаем категории по умолчанию
	catRepo.Create(domain.Category{Name: "Зарплата", Type: "доход"})
	catRepo.Create(domain.Category{Name: "Кэшбэк", Type: "доход"})
	catRepo.Create(domain.Category{Name: "Еда", Type: "расход"})
	catRepo.Create(domain.Category{Name: "Транспорт", Type: "расход"})
	catRepo.Create(domain.Category{Name: "Развлечения", Type: "расход"})

	catSvc := service.NewCategoryService(func() (repo.CategoryRepo, bool) { return catRepo, true })
	opSvc := service.NewOperationService(func() (repo.OperationRepo, bool) { return opRepo, true }, bankRepo)
	bankSvc := service.NewBankService(bankRepo)

	return &Facade{
		BankSvc: bankSvc,
		CatSvc:  catSvc,
		OpSvc:   opSvc,
		store:   store,
	}
}

// Экспорт данных в JSON файл
func (f *Facade) ExportToJSON(filename string) error {
	data := domain.ExportData{
		Accounts:   f.ListAccounts(),
		Categories: f.ListCategories(),
		Operations: f.ListOperations(),
	}

	exporter := &importer.JSONExporter{}
	return exporter.Export(data, filename)
}

// Импорт данных из JSON файла
func (f *Facade) ImportFromJSON(filename string) error {
	if !importer.FileExists(filename) {
		return importer.ErrNotFound
	}

	jsonImporter := &importer.JSONImporter{}
	result, err := importer.ImportFromFile(filename, jsonImporter)
	if err != nil {
		return err
	}

	data, ok := result.(domain.ExportData)
	if !ok {
		return importer.ErrNotImplemented
	}

	// Создаем новый store с импортированными данными
	newStore := repo.NewInMemory()

	// Импортируем счета
	for _, account := range data.Accounts {
		newStore.BankAccountRepo().Create(account)
	}

	// Импортируем категории (перезаписываем существующие)
	for _, category := range data.Categories {
		newStore.CategoryRepo().Create(category)
	}

	// Импортируем операции
	for _, operation := range data.Operations {
		newStore.OperationRepo().Create(operation)
	}

	bankRepo := newStore.BankAccountRepo()
	catRepo := newStore.CategoryRepo()
	opRepo := newStore.OperationRepo()

	f.CatSvc = service.NewCategoryService(func() (repo.CategoryRepo, bool) { return catRepo, true })
	f.OpSvc = service.NewOperationService(func() (repo.OperationRepo, bool) { return opRepo, true }, bankRepo)
	f.BankSvc = service.NewBankService(bankRepo)
	f.store = newStore

	return nil
}

func (f *Facade) CreateAccount(a domain.BankAccount) (domain.BankAccount, error) {
	return f.BankSvc.CreateAccount(a)
}

func (f *Facade) ListAccounts() []domain.BankAccount {
	return f.BankSvc.ListAccounts()
}

func (f *Facade) UpdateAccount(a domain.BankAccount) (domain.BankAccount, error) {
	return f.BankSvc.UpdateAccount(a)
}

func (f *Facade) DeleteAccount(id int64) error {
	return f.BankSvc.DeleteAccount(id)
}

func (f *Facade) CreateCategory(c domain.Category) (domain.Category, error) {
	return f.CatSvc.CreateCategory(c)
}

func (f *Facade) ListCategories() []domain.Category {
	return f.CatSvc.ListCategories()
}

func (f *Facade) UpdateCategory(c domain.Category) (domain.Category, error) {
	return f.CatSvc.UpdateCategory(c)
}

func (f *Facade) DeleteCategory(id int64) error {
	return f.CatSvc.DeleteCategory(id)
}

func (f *Facade) CreateOperation(o domain.Operation) (domain.Operation, error) {
	return f.OpSvc.CreateOperation(o)
}

func (f *Facade) ListOperations() []domain.Operation {
	return f.OpSvc.ListOperations()
}

func (f *Facade) GetOperation(id int64) (domain.Operation, error) {
	return f.OpSvc.GetOperation(id)
}

func (f *Facade) UpdateOperation(o domain.Operation) (domain.Operation, error) {
	return f.OpSvc.UpdateOperation(o)
}

func (f *Facade) DeleteOperation(id int64) error {
	return f.OpSvc.DeleteOperation(id)
}
