package main

import (
	"encoding/json"
	"io/ioutil"
)

const dataFile = "expenses.json"

func loadExpenses() []Expense {
	var expenses []Expense
	file, err := ioutil.ReadFile(dataFile)
	if err != nil {
		return expenses
	}
	json.Unmarshal(file, &expenses)
	return expenses
}

func saveExpenses(expenses []Expense) {
	data, _ := json.MarshalIndent(expenses, "", "  ")
	ioutil.WriteFile(dataFile, data, 0644)
}

func getNextID(expenses []Expense) int {
	maxID := 0
	for _, e := range expenses {
		if e.ID > maxID {
			maxID = e.ID
		}
	}
	return maxID + 1
}
