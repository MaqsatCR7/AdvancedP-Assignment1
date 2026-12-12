# Assignment 1 — Go Basics

A single Go module (`github.com/MaqsatCR7/assignment1`) implementing four core exercises (`library`, `shapes`, `company`, `bank`) unified by an interactive command-line menu in `main.go`.

---

## Project Structure

```text
assignment1/
├── go.mod
├── main.go               # Main interactive CLI menu connecting all 4 packages
├── library/
│   └── library.go        # Book management system (CRUD + CLI menu)
├── shapes/
│   └── shapes.go         # Shape interface & geometric calculations
├── company/
│   └── company.go        # Employee interface & company staff management
├── bank/
│   └── bank.go           # Bank account operations, history & CLI menu
└── README.md
```

---

## Features & Packages

### 1. `library` Package
- Manages a collection of books using a `Book` struct and a `map` for fast lookup by book ID.
- Supports adding new books, borrowing available books, returning borrowed books, and listing all books via an interactive console menu (`library.RunMenu()`).

### 2. `shapes` Package
- Defines the `Shape` interface with `Area() float64` and `Perimeter() float64` methods.
- Implemented by four geometric types: `Rectangle`, `Circle`, `Square`, and `Triangle`.
- Demonstrates polymorphism by iterating over a `[]Shape` slice in `shapes.PrintShapes()`.

### 3. `company` Package
- Defines the `Employee` interface with a `GetDatails() string` method.
- Implemented by `FullEmloyee` (monthly salary) and `TimeSalaryman` (hourly rate and hours worked).
- Stores different employee types together inside a `map[uint64]Emloyee` in the `Company` struct (`company.RunDemo()`).

### 4. `bank` Package
- Implements a `BankAcc` struct with `Deposit`, `Withdraw`, and `GetBalance` methods using pointer receivers to safely mutate account state.
- Validates all inputs (prevents negative/zero amounts and overdraft withdrawals) and records every successful operation in a transaction history slice (`bank.RunMenu()`).

---

## How to Run

1. Make sure **Go (1.21+)** is installed on your machine.
2. Clone the repository and navigate to the project root:
   ```bash
   git clone [https://github.com/MaqsatCR7/assignment1.git](https://github.com/MaqsatCR7/assignment1.git)
   cd assignment1
   ```
3. Run the application:
   ```bash
   go run .
   ```
4. Use the main menu (`1`–`4`) to test each package, or enter `0` to exit.

---

## AI Usage
I used only Gemini to understand the Go programming language and the requirements of Assignment 1. First, I learned how all the functions, structs, interfaces, maps, and slices work in Go. After seeing how the structure works, I wrote all the code myself—honestly, without any jokes. Finally, I understand 100% of the assignment functions and about 90% of how the code works under the hood.I can after this assgnment explain all part code 
