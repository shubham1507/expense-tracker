package main

import (
	"fmt"
	"time"
)

type Expense struct {
	ID          int     `json:"ID"`
	Date        string  `json:"Date"`
	Description string  `json:"Description"`
	Amount      float64 `json:"Amount"`
	Category    string  `json:"Category"`
}

func AddExpense(desc string, amount float64, category string) {
	expenses := loadExpenses()
	id := getNextID(expenses)
	newExpense := Expense{
		ID:          id,
		Date:        time.Now().Format("2006-01-02"),
		Description: desc,
		Amount:      amount,
		Category:    category,
	}
	expenses = append(expenses, newExpense)
	saveExpenses(expenses)
	fmt.Printf("Expense added successfully (ID: %d)\n", id)
}

func UpdateExpense(id int, desc string, amount float64, category string) {
	expenses := loadExpenses()
	for i, exp := range expenses {
		if exp.ID == id {
			if desc != "" {
				expenses[i].Description = desc
			}
			if amount >= 0 {
				expenses[i].Amount = amount
			}
			if category != "" {
				expenses[i].Category = category
			}
			saveExpenses(expenses)
			fmt.Println("Expense updated successfully")
			return
		}
	}
	fmt.Println("Expense ID not found")
}

func DeleteExpense(id int) {
	expenses := loadExpenses()
	for i, exp := range expenses {
		if exp.ID == id {
			expenses = append(expenses[:i], expenses[i+1:]...)
			saveExpenses(expenses)
			fmt.Println("Expense deleted successfully")
			return
		}
	}
	fmt.Println("Expense ID not found")
}

func ListExpenses() {
	expenses := loadExpenses()
	fmt.Println("ID  Date       Description  Amount  Category")
	for _, exp := range expenses {
		fmt.Printf("%-3d %-10s %-12s $%.2f %s\n", exp.ID, exp.Date, exp.Description, exp.Amount, exp.Category)
	}
}

func Summary() {
	expenses := loadExpenses()
	total := 0.0
	for _, exp := range expenses {
		total += exp.Amount
	}
	fmt.Printf("Total expenses: $%.2f\n", total)
}

func SummaryByMonth(month int) {
	expenses := loadExpenses()
	total := 0.0
	for _, exp := range expenses {
		t, _ := time.Parse("2006-01-02", exp.Date)
		if int(t.Month()) == month && t.Year() == time.Now().Year() {
			total += exp.Amount
		}
	}
	fmt.Printf("Total expenses for %s: $%.2f\n", time.Month(month), total)
}
