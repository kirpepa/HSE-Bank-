package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"hsebank/internal/domain"
	"hsebank/internal/facade"
)

func Run() {
	f := facade.NewFacade()
	r := bufio.NewReader(os.Stdin)
	fmt.Println("=== HSE-Bank: Учёт финансов (консоль) ===")
	for {
		fmt.Println()
		fmt.Println("1) Управление счетами")
		fmt.Println("2) Управление категориями")
		fmt.Println("3) Операции")
		fmt.Println("4) Аналитика (простая)")
		fmt.Println("5) Экспорт/Импорт (JSON)")
		fmt.Println("0) Выход")
		fmt.Print("Выберите опцию: ")
		line, _ := r.ReadString('\n')
		line = strings.TrimSpace(line)
		switch line {
		case "1":
			accountsMenu(r, f)
		case "2":
			categoriesMenu(r, f)
		case "3":
			operationsMenu(r, f)
		case "4":
			analyticsMenu(r, f)
		case "5":
			exportImportMenu(r, f)
		case "0":
			fmt.Println("Выход. Пока!")
			return
		default:
			fmt.Println("Неизвестная опция")
		}
	}
}

func accountsMenu(r *bufio.Reader, f *facade.Facade) {
	for {
		fmt.Println("--- Управление счетами ---")
		fmt.Println("1) Создать счёт")
		fmt.Println("2) Список счётов")
		fmt.Println("3) Редактировать счёт")
		fmt.Println("4) Удалить счёт")
		fmt.Println("0) Назад")
		fmt.Print("Выберите: ")
		line, _ := r.ReadString('\n')
		line = strings.TrimSpace(line)
		switch line {
		case "1":
			fmt.Print("Название: ")
			name, _ := r.ReadString('\n')
			name = strings.TrimSpace(name)
			fmt.Print("Начальный баланс: ")
			balS, _ := r.ReadString('\n')
			balS = strings.TrimSpace(balS)
			bal, _ := strconv.ParseFloat(balS, 64)
			a := domain.BankAccount{Name: name, Balance: bal}
			account, err := f.CreateAccount(a)
			if err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Printf("Счёт создан с ID: %d\n", account.ID)
			}
		case "2":
			list := f.ListAccounts()
			fmt.Println("Счета:")
			for _, v := range list {
				fmt.Printf("#%d %s — %.2f\n", v.ID, v.Name, v.Balance)
			}
		case "3":
			fmt.Print("ID счёта для редактирования: ")
			idS, _ := r.ReadString('\n')
			idS = strings.TrimSpace(idS)
			id, _ := strconv.ParseInt(idS, 10, 64)
			accs := f.ListAccounts()
			var found *domain.BankAccount
			for _, v := range accs {
				if v.ID == id {
					vv := v
					found = &vv
				}
			}
			if found == nil {
				fmt.Println("Счёт не найден")
				continue
			}
			fmt.Printf("Новое имя (оставьте пустым чтобы не менять) [текущее: %s]: ", found.Name)
			nm, _ := r.ReadString('\n')
			nm = strings.TrimSpace(nm)
			if nm != "" {
				found.Name = nm
			}
			fmt.Printf("Новый баланс (текущее: %.2f): ", found.Balance)
			balS, _ := r.ReadString('\n')
			balS = strings.TrimSpace(balS)
			if balS != "" {
				bal, _ := strconv.ParseFloat(balS, 64)
				found.Balance = bal
			}
			_, err := f.UpdateAccount(*found)
			if err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Println("Счёт обновлен")
			}
		case "4":
			fmt.Print("ID счёта для удаления: ")
			idS, _ := r.ReadString('\n')
			idS = strings.TrimSpace(idS)
			id, _ := strconv.ParseInt(idS, 10, 64)
			if err := f.DeleteAccount(id); err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Println("Счёт удален")
			}
		case "0":
			return
		default:
			fmt.Println("Неизвестная опция")
		}
	}
}

func categoriesMenu(r *bufio.Reader, f *facade.Facade) {
	for {
		fmt.Println("--- Категории ---")
		fmt.Println("1) Создать категорию")
		fmt.Println("2) Список категорий")
		fmt.Println("3) Редактировать категорию")
		fmt.Println("4) Удалить категорию")
		fmt.Println("0) Назад")
		fmt.Print("Выберите: ")
		line, _ := r.ReadString('\n')
		line = strings.TrimSpace(line)
		switch line {
		case "1":
			fmt.Print("Имя категории: ")
			name, _ := r.ReadString('\n')
			name = strings.TrimSpace(name)
			fmt.Print("Тип (доход/расход): ")
			t, _ := r.ReadString('\n')
			t = strings.TrimSpace(t)
			c := domain.Category{Name: name, Type: t}
			category, err := f.CreateCategory(c)
			if err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Printf("Категория создана с ID: %d\n", category.ID)
			}
		case "2":
			list := f.ListCategories()
			fmt.Println("Категории:")
			for _, v := range list {
				fmt.Printf("#%d %s — %s\n", v.ID, v.Name, v.Type)
			}
		case "3":
			fmt.Print("ID категории для редактирования: ")
			idS, _ := r.ReadString('\n')
			idS = strings.TrimSpace(idS)
			id, _ := strconv.ParseInt(idS, 10, 64)
			cats := f.ListCategories()
			var found *domain.Category
			for _, v := range cats {
				if v.ID == id {
					vv := v
					found = &vv
				}
			}
			if found == nil {
				fmt.Println("Категория не найдена")
				continue
			}
			fmt.Printf("Новое имя (текущее: %s): ", found.Name)
			nm, _ := r.ReadString('\n')
			nm = strings.TrimSpace(nm)
			if nm != "" {
				found.Name = nm
			}
			fmt.Printf("Новый тип (текущее: %s): ", found.Type)
			tp, _ := r.ReadString('\n')
			tp = strings.TrimSpace(tp)
			if tp != "" {
				found.Type = tp
			}
			_, err := f.UpdateCategory(*found)
			if err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Println("Категория обновлена")
			}
		case "4":
			fmt.Print("ID категории для удаления: ")
			idS, _ := r.ReadString('\n')
			idS = strings.TrimSpace(idS)
			id, _ := strconv.ParseInt(idS, 10, 64)
			if err := f.DeleteCategory(id); err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Println("Категория удалена")
			}
		case "0":
			return
		default:
			fmt.Println("Неизвестная опция")
		}
	}
}

func operationsMenu(r *bufio.Reader, f *facade.Facade) {
	for {
		fmt.Println("--- Операции ---")
		fmt.Println("1) Создать операцию")
		fmt.Println("2) Список операций")
		fmt.Println("3) Редактировать операцию")
		fmt.Println("4) Удалить операцию")
		fmt.Println("0) Назад")
		fmt.Print("Выберите: ")
		line, _ := r.ReadString('\n')
		line = strings.TrimSpace(line)
		switch line {
		case "1":
			// Показываем доступные счета
			accounts := f.ListAccounts()
			if len(accounts) == 0 {
				fmt.Println("Сначала создайте счёт!")
				continue
			}
			fmt.Println("Доступные счета:")
			for _, acc := range accounts {
				fmt.Printf("#%d %s — %.2f\n", acc.ID, acc.Name, acc.Balance)
			}

			// Показываем доступные категории
			categories := f.ListCategories()
			fmt.Println("Доступные категории:")
			for _, cat := range categories {
				fmt.Printf("#%d %s — %s\n", cat.ID, cat.Name, cat.Type)
			}

			fmt.Print("Тип (доход/расход): ")
			t, _ := r.ReadString('\n')
			t = strings.TrimSpace(t)

			fmt.Print("ID счёта: ")
			accS, _ := r.ReadString('\n')
			accS = strings.TrimSpace(accS)
			accID, _ := strconv.ParseInt(accS, 10, 64)

			fmt.Print("Сумма: ")
			amS, _ := r.ReadString('\n')
			amS = strings.TrimSpace(amS)
			am, _ := strconv.ParseFloat(amS, 64)

			fmt.Print("Дата (DD-MM-YYYY): ")
			d, _ := r.ReadString('\n')
			d = strings.TrimSpace(d)

			fmt.Print("Описание: ")
			desc, _ := r.ReadString('\n')
			desc = strings.TrimSpace(desc)

			fmt.Print("ID категории: ")
			catS, _ := r.ReadString('\n')
			catS = strings.TrimSpace(catS)
			catID, _ := strconv.ParseInt(catS, 10, 64)

			op := domain.Operation{
				Type:        t,
				AccountID:   accID,
				Amount:      am,
				Date:        d,
				Description: desc,
				CategoryID:  catID,
			}
			operation, err := f.CreateOperation(op)
			if err != nil {
				fmt.Println("Ошибка создания операции:", err)
			} else {
				fmt.Printf("Операция создана с ID: %d\n", operation.ID)
			}
		case "2":
			list := f.ListOperations()
			fmt.Println("Операции:")
			for _, v := range list {
				fmt.Printf("#%d %s %.2f (счёт: %d, категория: %d) %s\n",
					v.ID, v.Type, v.Amount, v.AccountID, v.CategoryID, v.Date)
			}
		case "3":
			fmt.Print("ID операции для редактирования: ")
			idS, _ := r.ReadString('\n')
			idS = strings.TrimSpace(idS)
			id, _ := strconv.ParseInt(idS, 10, 64)

			// Получаем операцию по ID
			op, err := f.GetOperation(id)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}

			fmt.Printf("Тип (текущий: %s): ", op.Type)
			t, _ := r.ReadString('\n')
			t = strings.TrimSpace(t)
			if t != "" {
				op.Type = t
			}

			fmt.Printf("ID счёта (текущий: %d): ", op.AccountID)
			accS, _ := r.ReadString('\n')
			accS = strings.TrimSpace(accS)
			if accS != "" {
				accID, _ := strconv.ParseInt(accS, 10, 64)
				op.AccountID = accID
			}

			fmt.Printf("Сумма (текущая: %.2f): ", op.Amount)
			amS, _ := r.ReadString('\n')
			amS = strings.TrimSpace(amS)
			if amS != "" {
				am, _ := strconv.ParseFloat(amS, 64)
				op.Amount = am
			}

			fmt.Printf("Дата (текущая: %s): ", op.Date)
			d, _ := r.ReadString('\n')
			d = strings.TrimSpace(d)
			if d != "" {
				op.Date = d
			}

			fmt.Printf("Описание (текущее: %s): ", op.Description)
			desc, _ := r.ReadString('\n')
			desc = strings.TrimSpace(desc)
			if desc != "" {
				op.Description = desc
			}

			fmt.Printf("ID категории (текущий: %d): ", op.CategoryID)
			catS, _ := r.ReadString('\n')
			catS = strings.TrimSpace(catS)
			if catS != "" {
				catID, _ := strconv.ParseInt(catS, 10, 64)
				op.CategoryID = catID
			}

			_, err = f.UpdateOperation(op)
			if err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Println("Операция обновлена")
			}
		case "4":
			fmt.Print("ID операции для удаления: ")
			idS, _ := r.ReadString('\n')
			idS = strings.TrimSpace(idS)
			id, _ := strconv.ParseInt(idS, 10, 64)
			if err := f.DeleteOperation(id); err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Println("Операция удалена")
			}
		case "0":
			return
		default:
			fmt.Println("Неизвестная опция")
		}
	}
}

func analyticsMenu(r *bufio.Reader, f *facade.Facade) {
	fmt.Println("--- Аналитика ---")
	ops := f.ListOperations()
	var income, expense float64
	for _, v := range ops {
		if v.Type == "доход" {
			income += v.Amount
		} else {
			expense += v.Amount
		}
	}
	fmt.Printf("Всего доходов: %.2f\n", income)
	fmt.Printf("Всего расходов: %.2f\n", expense)
	fmt.Printf("Баланс (разница): %.2f\n", income-expense)
}

func exportImportMenu(r *bufio.Reader, f *facade.Facade) {
	for {
		fmt.Println("--- Экспорт/Импорт данных ---")
		fmt.Println("1) Экспорт в JSON")
		fmt.Println("2) Импорт из JSON")
		fmt.Println("0) Назад")
		fmt.Print("Выберите: ")
		line, _ := r.ReadString('\n')
		line = strings.TrimSpace(line)
		switch line {
		case "1":
			fmt.Print("Введите имя файла для экспорта (например: data.json): ")
			filename, _ := r.ReadString('\n')
			filename = strings.TrimSpace(filename)
			if filename == "" {
				filename = "hsebank_data.json"
			}
			err := f.ExportToJSON(filename)
			if err != nil {
				fmt.Println("Ошибка при экспорте:", err)
			} else {
				fmt.Printf("Данные успешно экспортированы в файл: %s\n", filename)

				// Показываем что было экспортировано
				accounts := f.ListAccounts()
				categories := f.ListCategories()
				operations := f.ListOperations()

				fmt.Printf("Экспортировано: %d счетов, %d категорий, %d операций\n",
					len(accounts), len(categories), len(operations))
			}
		case "2":
			fmt.Print("Введите имя файла для импорта (например: data.json): ")
			filename, _ := r.ReadString('\n')
			filename = strings.TrimSpace(filename)
			if filename == "" {
				filename = "hsebank_data.json"
			}

			fmt.Println("Внимание! Текущие данные будут заменены.")
			fmt.Print("Продолжить? (y/n): ")
			confirm, _ := r.ReadString('\n')
			confirm = strings.TrimSpace(strings.ToLower(confirm))

			if confirm == "y" || confirm == "yes" || confirm == "д" || confirm == "да" {
				err := f.ImportFromJSON(filename)
				if err != nil {
					fmt.Println("Ошибка при импорте:", err)
				} else {
					fmt.Printf("Данные успешно импортированы из файл: %s\n", filename)

					// Показываем что было импортировано
					accounts := f.ListAccounts()
					categories := f.ListCategories()
					operations := f.ListOperations()

					fmt.Printf("Импортировано: %d счетов, %d категорий, %d операций\n",
						len(accounts), len(categories), len(operations))
				}
			} else {
				fmt.Println("Импорт отменен")
			}
		case "0":
			return
		default:
			fmt.Println("Неизвестная опция")
		}
	}
}
