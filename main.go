package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/bayga-mk/assignment1/bank"
	"github.com/bayga-mk/assignment1/company"
	"github.com/bayga-mk/assignment1/library"
	"github.com/bayga-mk/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	account := bank.NewBankAccount("A001", "Account Holder")

	for {
		fmt.Println("\n=== Main Menu ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			lib.Run(scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			account.Run(scanner)
		case "0":
			return
		default:
			fmt.Println("Invalid option")
		}
	}
}
