package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDeposit(t *testing.T) {
	account := BankAccount{
		Owner:   "Alex",
		Balance: 500,
	}

	err := account.deposit(200)

	if err != nil {
		t.Fatal("Неожиданная ошибка:", err)
	}

	if account.Balance != 700 {
		t.Errorf("Ожидали 700, получили %d", account.Balance)
	}
}

func TestWithdraw(t *testing.T) {
	account := BankAccount{
		Owner:   "Alex",
		Balance: 1000,
	}

	err := account.withdraw(300)

	if err != nil {
		t.Fatal("Неожиданная ошибка:", err)
	}

	if account.Balance != 700 {
		t.Errorf("Ожидали 700, получили %d", account.Balance)
	}
}

func TestDepositInvalidAmount(t *testing.T) {
	account := BankAccount{
		Owner:   "Alex",
		Balance: 500,
	}
	err := account.deposit(-50)
	if err == nil {
		t.Fatal("Ожидали ошибку , но получили nil")
	}
	if account.Balance != 500 {
		t.Errorf("Ожидали 500 , получили %d ", account.Balance)
	}

}

func TestWithdrawInsufficientFunds(t *testing.T) {
	account := BankAccount{
		Owner:   "Alex",
		Balance: 500,
	}
	err := account.withdraw(800)
	if err == nil {
		t.Fatal("Ожидали ошибку , а получили nil")
	}
	if account.Balance != 500 {
		t.Errorf("Ожидали 500 , получили %d", account.Balance)
	}
}
func TestWithdrawAllMoney(t *testing.T) {
	account := BankAccount{
		Owner:   "Alex",
		Balance: 500,
	}
	err := account.withdraw(500)
	if err != nil {
		t.Fatal("Неожиданная ошибка")
	}
	if account.Balance != 0 {
		t.Errorf("Ожидали 0 , а получили %d", account.Balance)
	}
}

func TestWithdrawTable(t *testing.T) {
	tests := []struct {
		balance int
		amount  int
		want    int
	}{
		{1000, 300, 700},
		{500, 500, 0},
		{800, 200, 600},
	}
	for _, tt := range tests {
		account := BankAccount{
			Balance: tt.balance,
		}
		err := account.withdraw(tt.amount)
		t.Log(account.Balance, err)
		if err != nil {
			t.Fatalf("Неожиднная ошибка ")
		}
		if account.Balance != tt.want {
			t.Errorf("Ожидали %d ,получили %d", tt.want, account.Balance)
		}
	}
}

func TestSaveAccount(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "account.json")

	account := BankAccount{
		Owner:   "Alex",
		Balance: 750,
		History: []Operation{
			{Type: "deposit", Amount: 200},
			{Type: "withdraw", Amount: 100},
		},
	}
	err := saveAccount(account, filename)
	if err != nil {
		t.Fatalf("Неожиднная ошибка: %v", err)
	}
	savedData, err := os.ReadFile(filename)

	if err != nil {
		t.Fatalf("Ошибка чтения: %v", err)
	}
	var loadedAccount BankAccount
	err = json.Unmarshal(savedData, &loadedAccount)
	if err != nil {
		t.Fatalf("Ошибка восстановления %v", err)
	}
	if loadedAccount.Balance != account.Balance {
		t.Errorf(
			"Ожидали %d, получили %d",
			account.Balance,
			loadedAccount.Balance,
		)
	}
	if loadedAccount.Owner != account.Owner {
		t.Errorf(
			"Ожидали %s, получили %s",
			account.Owner,
			loadedAccount.Owner,
		)
	}
	if len(loadedAccount.History) != len(account.History) {
		t.Fatalf(
			"Ожидали %d операций, получили %d",
			len(account.History),
			len(loadedAccount.History),
		)
	}
	for i, op := range account.History {
		if op.Amount != loadedAccount.History[i].Amount {
			t.Errorf("Ожидали %d, получили %d",
				op.Amount,
				loadedAccount.History[i].Amount)

		}
		if op.Type != loadedAccount.History[i].Type {
			t.Errorf("Ожидали %s, а получили %s",
				op.Type,
				loadedAccount.History[i].Type,
			)
		}
	}
}

func TestLoadAccount(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "account.json")
	account := BankAccount{
		Owner:   "Alex",
		Balance: 1000,
		History: []Operation{
			{Type: "deposit", Amount: 300},
			{Type: "withdraw", Amount: 100},
		},
	}
	err := saveAccount(account, filename)
	if err != nil {
		t.Fatalf("Ошибка сохранения %v", err)
	}
	var loadedAccount BankAccount
	err = loadAccount(&loadedAccount, filename)
	if err != nil {
		t.Fatalf("Ошибка загрузки %v", err)
	}
	if account.Balance != loadedAccount.Balance {
		t.Errorf("Ожидали %d, получили %d",
			account.Balance,
			loadedAccount.Balance)
	}
	if loadedAccount.Owner != account.Owner {
		t.Errorf(
			"Ожидали %s, получили %s",
			account.Owner,
			loadedAccount.Owner,
		)
	}
	if len(loadedAccount.History) != len(account.History) {
		t.Fatalf(
			"Ожидали %d операций, получили %d",
			len(account.History),
			len(loadedAccount.History),
		)
	}
	for i, op := range account.History {
		if op.Amount != loadedAccount.History[i].Amount {
			t.Errorf("Ожидали %d, получили %d",
				op.Amount,
				loadedAccount.History[i].Amount)

		}
		if op.Type != loadedAccount.History[i].Type {
			t.Errorf("Ожидали %s, а получили %s",
				op.Type,
				loadedAccount.History[i].Type,
			)
		}
	}
}

func TestLoadAccountInvalidJSON(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "account.json")
	err := os.WriteFile(filename, []byte("broken json"), 0600)
	if err != nil {
		t.Fatalf("Ошибка записи файла %v", err)
	}
	var account BankAccount
	err = loadAccount(&account, filename)
	if err == nil {
		t.Fatalf("Ожидали ошибку загрузки, получили  nil")
	}
}
func TestLoadAccountFileNotExist(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing.json")
	account := BankAccount{
		Owner:   "ALex",
		Balance: 1000,
	}
	err := loadAccount(&account, filename)
	if err != nil {
		t.Fatalf("Неожиданная ошибка %v", err)
	}
	if account.Balance != 1000 {
		t.Errorf("Ожидали 1000, получили %d", account.Balance)
	}
}
func TestLoadAccountReadError(t *testing.T) {
	filename := t.TempDir()
	account := BankAccount{
		Owner:   "Alex",
		Balance: 1000,
	}
	err := loadAccount(&account, filename)
	if err == nil {
		t.Fatalf("Ожидали Ошибку чтения, получили nil")
	}
}

func TestSaveAccountRenameError(t *testing.T) {
	filename := t.TempDir()
	account := BankAccount{
		Owner:   "Alex",
		Balance: 1000,
	}
	err := saveAccount(account, filename)

	if err == nil {
		t.Fatal("Ожидали ошибку переименования, получили nil")
	}

	tempFilename := filename + ".tmp"

	_, statErr := os.Stat(tempFilename)

	if !os.IsNotExist(statErr) {
		t.Fatalf("Ожидали отсутствие временного файла, получили: %v", statErr)
	}

}
func TestSaveAccountWriteError(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "missing", "account.json")

	account := BankAccount{
		Owner:   "Alex",
		Balance: 1000,
	}
	err := saveAccount(account, filename)
	if err == nil {
		t.Fatalf("Ожидали ошибку записи, получили nil")
	}

}
func TestSaveAccountOverwrite(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "account.json")

	account := BankAccount{
		Owner:   "Alex",
		Balance: 1000,
	}

	err := saveAccount(account, filename)
	if err != nil {
		t.Fatalf("Ошибка первого сохранения: %v", err)
	}
	account.Balance = 500
	err = saveAccount(account, filename)
	if err != nil {
		t.Fatalf("Ошибка второго  сохранения: %v", err)
	}
	savedData, err := os.ReadFile(filename)

	if err != nil {
		t.Fatalf("Ошибка чтения файла: %v", err)
	}
	var loadedAccount BankAccount
	err = json.Unmarshal(savedData, &loadedAccount)
	if err != nil {
		t.Fatalf("Ошибка восстановления %v", err)
	}
	if loadedAccount.Balance != account.Balance {
		t.Errorf("Ождали %d , получиили %d",
			account.Balance,
			loadedAccount.Balance)
	}
}
