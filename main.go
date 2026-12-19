package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/diway7/assignment1/bank"
	"github.com/diway7/assignment1/company"
	"github.com/diway7/assignment1/library"
	"github.com/diway7/assignment1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	lib := library.NewLibrary()
	comp := company.NewCompany()
	acc := bank.NewBankAccount("KZ0001", "Diana")

	for {
		fmt.Println("\n1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit")
		fmt.Print("> ")

		input, err := reader.ReadString('\n')
		if err != nil && len(input) == 0 {
			fmt.Println("Input error:", err)
			return
		}

		switch strings.TrimSpace(input) {
		case "1":
			lib.Run(reader)
		case "2":
			shapes.Run()
		case "3":
			comp.Run()
		case "4":
			acc.Run(reader)
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
