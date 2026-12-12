package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/MaqsatCR7/assignment1/bank"
	"github.com/MaqsatCR7/assignment1/company"
	"github.com/MaqsatCR7/assignment1/library"
	"github.com/MaqsatCR7/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\nAssignment 1 Main Menu")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			library.RunMenu()
		case "2":
			shapes.PrintShapes()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu()
		case "0":
			fmt.Println("Goodbye")
			return
		default:
			fmt.Println("Invalid option, please try again")
		}
	}
}
