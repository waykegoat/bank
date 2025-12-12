package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	ErrInsufficientFunds   = errors.New("недостаточно средств на счете")
	ErrInvalidAmount       = errors.New("некорректная сумма (должна быть положительной)")
	ErrAccountNotFound     = errors.New("счет не найден")
	ErrSameAccountTransfer = errors.New("попытка перевода на тот же счет")
)

type AccountService interface {
	Deposit(amount float64) error
	Withdraw(amount float64) error
	Transfer(to AccountService, amount float64) error
	GetBalance() float64
	GetStatement() string
}

type Storage interface {
	SaveAccount(account *Account) error
	LoadAccount(accountID string) (*Account, error)
	GetAllAccounts() ([]*Account, error)
}

type Transaction struct {
	Type      string
	Amount    float64
	Timestamp time.Time
	From      string
	To        string
}

type Account struct {
	ID           string
	OwnerName    string
	Balance      float64
	Transactions []Transaction
}

type MemoryStorage struct {
	accounts map[string]*Account
}

func (a *Account) Deposit(amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:      "ДЕПОЗИТ",
		Amount:    amount,
		Timestamp: time.Now(),
		From:      "ВНЕШНИЙ",
		To:        a.ID,
	})

	return nil
}

func (a *Account) Withdraw(amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	if a.Balance < amount {
		return ErrInsufficientFunds
	}

	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:      "СНЯТИЕ",
		Amount:    amount,
		Timestamp: time.Now(),
		From:      a.ID,
		To:        "ВНЕШНИЙ",
	})

	return nil
}

func (a *Account) Transfer(to AccountService, amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	if a.Balance < amount {
		return ErrInsufficientFunds
	}

	toAccount, ok := to.(*Account)
	if !ok {
		return errors.New("ошибка приведения типа")
	}

	if a.ID == toAccount.ID {
		return ErrSameAccountTransfer
	}

	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:      "ПЕРЕВОД (ИСХОДЯЩИЙ)",
		Amount:    amount,
		Timestamp: time.Now(),
		From:      a.ID,
		To:        toAccount.ID,
	})

	toAccount.Balance += amount
	toAccount.Transactions = append(toAccount.Transactions, Transaction{
		Type:      "ПЕРЕВОД (ВХОДЯЩИЙ)",
		Amount:    amount,
		Timestamp: time.Now(),
		From:      a.ID,
		To:        toAccount.ID,
	})

	return nil
}

func (a *Account) GetBalance() float64 {
	return a.Balance
}

func (a *Account) GetStatement() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("\n=== ВЫПИСКА ПО СЧЕТУ %s ===\n", a.ID))
	sb.WriteString(fmt.Sprintf("Владелец: %s\n", a.OwnerName))
	sb.WriteString(fmt.Sprintf("Текущий баланс: %.2f ₽\n\n", a.Balance))
	sb.WriteString("История транзакций:\n")

	if len(a.Transactions) == 0 {
		sb.WriteString("  Транзакций нет\n")
	} else {
		for i, t := range a.Transactions {
			sb.WriteString(fmt.Sprintf("%d. [%s] %s: %.2f ₽",
				i+1,
				t.Timestamp.Format("02.01.2006 15:04:05"),
				t.Type,
				t.Amount))

			if t.From != "" && t.To != "" && t.Type == "ПЕРЕВОД (ИСХОДЯЩИЙ)" {
				sb.WriteString(fmt.Sprintf(" -> счет %s", t.To))
			} else if t.From != "" && t.To != "" && t.Type == "ПЕРЕВОД (ВХОДЯЩИЙ)" {
				sb.WriteString(fmt.Sprintf(" <- от счета %s", t.From))
			}

			sb.WriteString("\n")
		}
	}

	return sb.String()
}

func (a *Account) DisplayInfo() {
	fmt.Printf("\nСчет: %s\n", a.ID)
	fmt.Printf("Владелец: %s\n", a.OwnerName)
	fmt.Printf("Баланс: %.2f ₽\n", a.Balance)
	fmt.Printf("Количество транзакций: %d\n", len(a.Transactions))
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		accounts: make(map[string]*Account),
	}
}

func (ms *MemoryStorage) SaveAccount(account *Account) error {
	ms.accounts[account.ID] = account
	return nil
}

func (ms *MemoryStorage) LoadAccount(accountID string) (*Account, error) {
	account, exists := ms.accounts[accountID]
	if !exists {
		return nil, ErrAccountNotFound
	}
	return account, nil
}

func (ms *MemoryStorage) GetAllAccounts() ([]*Account, error) {
	accounts := make([]*Account, 0, len(ms.accounts))
	for _, account := range ms.accounts {
		accounts = append(accounts, account)
	}
	return accounts, nil
}

type BankSystem struct {
	storage Storage
	reader  *bufio.Reader
	nextID  int
}

func NewBankSystem() *BankSystem {
	return &BankSystem{
		storage: NewMemoryStorage(),
		reader:  bufio.NewReader(os.Stdin),
		nextID:  1000,
	}
}

func (bs *BankSystem) createAccount() *Account {
	fmt.Print("\nВведите имя владельца счета: ")
	name, _ := bs.reader.ReadString('\n')
	name = strings.TrimSpace(name)

	accountID := fmt.Sprintf("ACC%04d", bs.nextID)
	bs.nextID++

	account := &Account{
		ID:        accountID,
		OwnerName: name,
		Balance:   0,
	}

	bs.storage.SaveAccount(account)
	fmt.Printf("Счет создан! Номер счета: %s\n", accountID)

	return account
}

func (bs *BankSystem) findAccount() *Account {
	fmt.Print("Введите номер счета: ")
	accountID, _ := bs.reader.ReadString('\n')
	accountID = strings.TrimSpace(accountID)

	account, err := bs.storage.LoadAccount(accountID)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return nil
	}

	return account
}

func (bs *BankSystem) deposit(account *Account) {
	fmt.Print("Введите сумму для пополнения: ")
	amountStr, _ := bs.reader.ReadString('\n')
	amountStr = strings.TrimSpace(amountStr)

	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		fmt.Println("Ошибка: некорректная сумма")
		return
	}

	if err := account.Deposit(amount); err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Printf("Счет пополнен на %.2f ₽\n", amount)
		fmt.Printf("Новый баланс: %.2f ₽\n", account.GetBalance())
	}
}

func (bs *BankSystem) withdraw(account *Account) {
	fmt.Print("Введите сумму для снятия: ")
	amountStr, _ := bs.reader.ReadString('\n')
	amountStr = strings.TrimSpace(amountStr)

	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		fmt.Println("Ошибка: некорректная сумма")
		return
	}

	if err := account.Withdraw(amount); err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Printf("Снято %.2f ₽\n", amount)
		fmt.Printf("Новый баланс: %.2f ₽\n", account.GetBalance())
	}
}

func (bs *BankSystem) transfer(fromAccount *Account) {
	fmt.Print("Введите номер счета получателя: ")
	toAccountID, _ := bs.reader.ReadString('\n')
	toAccountID = strings.TrimSpace(toAccountID)

	toAccount, err := bs.storage.LoadAccount(toAccountID)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	fmt.Print("Введите сумму перевода: ")
	amountStr, _ := bs.reader.ReadString('\n')
	amountStr = strings.TrimSpace(amountStr)

	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		fmt.Println("Ошибка: некорректная сумма")
		return
	}

	if err := fromAccount.Transfer(toAccount, amount); err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Printf("Перевод %.2f ₽ на счет %s выполнен успешно\n", amount, toAccountID)
		fmt.Printf("Ваш новый баланс: %.2f ₽\n", fromAccount.GetBalance())
	}
}

func (bs *BankSystem) showAllAccounts() {
	accounts, err := bs.storage.GetAllAccounts()
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}

	if len(accounts) == 0 {
		fmt.Println("\nНет открытых счетов")
		return
	}

	fmt.Println("\n=== ВСЕ СЧЕТА ===")
	for _, account := range accounts {
		account.DisplayInfo()
		fmt.Println()
	}
}

func (bs *BankSystem) run() {
	var currentAccount *Account

	for {
		fmt.Println("\n=== БАНКОВСКОЕ ПРИЛОЖЕНИЕ ===")

		if currentAccount != nil {
			fmt.Printf("Текущий счет: %s (%s)\n", currentAccount.ID, currentAccount.OwnerName)
			fmt.Printf("Баланс: %.2f ₽\n", currentAccount.GetBalance())
			fmt.Println()
		}

		fmt.Println("1. Создать новый счет")
		fmt.Println("2. Выбрать счет")
		fmt.Println("3. Пополнить счет")
		fmt.Println("4. Снять средства")
		fmt.Println("5. Перевести на другой счет")
		fmt.Println("6. Показать баланс")
		fmt.Println("7. Получить выписку")
		fmt.Println("8. Показать все счета")
		fmt.Println("9. Выйти из счета")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		choiceStr, _ := bs.reader.ReadString('\n')
		choiceStr = strings.TrimSpace(choiceStr)
		choice, err := strconv.Atoi(choiceStr)
		if err != nil {
			fmt.Println("Ошибка: некорректный выбор")
			continue
		}

		switch choice {
		case 1:
			bs.createAccount()

		case 2:
			account := bs.findAccount()
			if account != nil {
				currentAccount = account
				fmt.Println("Счет выбран")
			}

		case 3:
			if currentAccount == nil {
				fmt.Println("Сначала выберите счет!")
			} else {
				bs.deposit(currentAccount)
			}

		case 4:
			if currentAccount == nil {
				fmt.Println("Сначала выберите счет!")
			} else {
				bs.withdraw(currentAccount)
			}

		case 5:
			if currentAccount == nil {
				fmt.Println("Сначала выберите счет!")
			} else {
				bs.transfer(currentAccount)
			}

		case 6:
			if currentAccount == nil {
				fmt.Println("Сначала выберите счет!")
			} else {
				fmt.Printf("\nБаланс счета %s: %.2f ₽\n",
					currentAccount.ID, currentAccount.GetBalance())
			}

		case 7:
			if currentAccount == nil {
				fmt.Println("Сначала выберите счет!")
			} else {
				fmt.Println(currentAccount.GetStatement())
			}

		case 8:
			bs.showAllAccounts()

		case 9:
			currentAccount = nil
			fmt.Println("Вы вышли из счета")

		case 0:
			fmt.Println("Выход из программы...")
			return

		default:
			fmt.Println("Неверный выбор")
		}
	}
}

func main() {
	fmt.Println("=== БАНКОВСКОЕ ПРИЛОЖЕНИЕ ===")
	fmt.Println("Добро пожаловать!")

	bank := NewBankSystem()
	bank.run()
}
