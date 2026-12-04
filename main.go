package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

type Operation struct {
	Type   string
	Amount int
}

type BankAccount struct {
	Owner   string
	Balance int
	History []Operation
}

func (a *BankAccount) withdraw(amount int) error {
	if amount <= 0 {
		return errors.New("Некоректная сумма")
	}
	if amount > a.Balance {
		return errors.New("Недостаточно средств")
	}
	a.Balance -= amount
	a.History = append(a.History, Operation{
		Type:   "withdraw",
		Amount: amount,
	})
	return nil
}
func (a *BankAccount) deposit(amount int) error {
	if amount <= 0 {
		return errors.New("Некоректная сумма")
	}
	a.Balance += amount
	a.History = append(a.History, Operation{
		Type:   "deposit",
		Amount: amount,
	})
	return nil
}
func printHistory(account BankAccount) {
	fmt.Println("История операций:")
	for i, op := range account.History {
		switch op.Type {
		case "withdraw":
			fmt.Println(i+1, "Cнятие", op.Amount)
		case "deposit":
			fmt.Println(i+1, "Пополнение", op.Amount)
		}

	}
}
func saveAccount(account BankAccount, filename string) error {
	data, err := json.Marshal(account)
	if err != nil {
		return err
	}
	tempFilename := filename + ".tmp"
	err = os.WriteFile(tempFilename, data, 0600)
	if err != nil {
		return err
	}
	err = os.Rename(tempFilename, filename)
	if err != nil {
		os.Remove(tempFilename)
		return err
	}
	return nil

}
func loadAccount(account *BankAccount, filename string) error {
	savedData, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("первый запуск программы")

	} else if err != nil {
		fmt.Println("ошибка чтения ", err)
		return err
	} else {
		err = json.Unmarshal(savedData, account)
		if err != nil {
			fmt.Println("Ошибка восстановления", err)
			return err
		}
	}
	return nil

}
func readInt() (int, error) {
	var input string
	_, err := fmt.Scan(&input)
	if err != nil {
		return 0, err
	}
	number, err := strconv.Atoi(input)
	if err != nil {
		return 0, err
	}
	return number, nil
}

func main() {

	account := BankAccount{
		Owner:   "Alex",
		Balance: 1000,
	}

	err := loadAccount(&account, "account.json")
	if err != nil {
		fmt.Println("Ошибка загрузки", err)
		return
	}

	var sum int
	var snyat int
	for {
		fmt.Println("1. Посмотреть баланс")
		fmt.Println("2. Пополнить счёт")
		fmt.Println("3. Снять деньги")
		fmt.Println("4. История операций")
		fmt.Println("5. Выход")
		fmt.Println("Выберите действие")
		choice, err := readInt()

		if err != nil {
			if errors.Is(err, io.EOF) {
				return
			}

			fmt.Println("Ошибка ввода:", err)
			continue
		}
		switch choice {
		case 1:
			fmt.Println(account.Balance)
		case 2:
			sum, err = readInt()

			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				fmt.Println("Введите корректную сумму")
				continue
			}
			err = account.deposit(sum)
			if err != nil {
				fmt.Println("Ошибка пополнения", err)
			} else {
				err := saveAccount(account, "account.json")
				if err != nil {
					fmt.Println("Ошибка сохранения", err)
				} else {
					fmt.Println("Новый баланс:", account.Balance)
					fmt.Println("Счет сохранен")
				}

			}

		case 3:
			snyat, err = readInt()

			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				fmt.Println("Введите корректную сумму")
				continue
			}
			err = account.withdraw(snyat)
			if err != nil {
				fmt.Println("Ошибка снятия", err)
			} else {
				err := saveAccount(account, "account.json")
				if err != nil {
					fmt.Println("Ошибка сохранения", err)
				} else {
					fmt.Println("Новый баланс:", account.Balance)
					fmt.Println("Счет сохранен")
				}
			}
		case 4:
			printHistory(account)
		case 5:
			err = saveAccount(account, "account.json")
			if err != nil {
				fmt.Println("Ошибка сохранения:", err)
				return
			}
			fmt.Println("Счёт сохранён")
			return
		default:
			fmt.Println("Неизвестный пункт меню")

		}
	}
}
