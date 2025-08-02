package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Expected 'add', 'update', 'delete', 'list', or 'summary' subcommands")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "add":
		addCmd := flag.NewFlagSet("add", flag.ExitOnError)
		desc := addCmd.String("description", "", "Description of the expense")
		amount := addCmd.Float64("amount", 0.0, "Amount of the expense")
		category := addCmd.String("category", "Misc", "Category of the expense")
		addCmd.Parse(os.Args[2:])
		if *desc == "" || *amount <= 0 {
			fmt.Println("Invalid input: Description and positive amount are required.")
			os.Exit(1)
		}
		AddExpense(*desc, *amount, *category)
	case "update":
		updateCmd := flag.NewFlagSet("update", flag.ExitOnError)
		id := updateCmd.Int("id", 0, "ID of the expense")
		desc := updateCmd.String("description", "", "New description")
		amount := updateCmd.Float64("amount", -1, "New amount")
		category := updateCmd.String("category", "", "New category")
		updateCmd.Parse(os.Args[2:])
		UpdateExpense(*id, *desc, *amount, *category)
	case "delete":
		delCmd := flag.NewFlagSet("delete", flag.ExitOnError)
		id := delCmd.Int("id", 0, "ID of the expense")
		delCmd.Parse(os.Args[2:])
		DeleteExpense(*id)
	case "list":
		ListExpenses()
	case "summary":
		sumCmd := flag.NewFlagSet("summary", flag.ExitOnError)
		month := sumCmd.Int("month", 0, "Month (1-12)")
		sumCmd.Parse(os.Args[2:])
		if *month == 0 {
			Summary()
		} else {
			SummaryByMonth(*month)
		}
	default:
		fmt.Println("Unknown command:", os.Args[1])
	}
}
