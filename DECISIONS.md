# Design Decisions

### 1. Why a map for books and employees, but a slice for bank transactions?
- **Map (`library` and `company`):** In `company/company.go`, I used `map[uint64]Emloyee` (and a map in `library/library.go`) because books and employees need fast $O(1)$ lookup by unique ID and easy duplicate checks (`if _, exist := amozon.emloyees[id]; exist`). Order does not matter there.
- **Slice (`bank`):** In `bank/bank.go`, I used `TransactionDate []string` because bank operations must stay in chronological order (first deposit, then withdrawal, etc.). Maps in Go do not keep order.

### 2. Why pointer receivers for BankAccount and Company/Library, but value receivers for Shapes?
- **Pointer receivers (`*BankAcc`, `*Company`):** In `bank/bank.go`, `Deposit` and `Withdraw` change `b.Balance` and append to `b.TransactionDate`. If I used a value receiver, Go would only change a copy and the real balance would stay `0`. The same applies to `AddEmployee` in `company/company.go`.
- **Value receivers (`Rectangle`, `Circle`, `Square`, `Triangle`):** In `shapes/shapes.go`, `Area()` and `Perimeter()` only read the struct fields and do not change anything.

### 3. How does storing `Employee` interface values in a map work?
In `company/company.go`, `Company.emloyees` has type `map[uint64]Emloyee`. Both `FullEmloyee` and `TimeSalaryman` implement `GetDatails() string`, so Go lets me store both types inside the same map and call `emp.GetDatails()` inside `ListEmployees()` without checking the exact struct type.

### 4. Error handling approach
In `bank/bank.go`, `Deposit` and `Withdraw` return `errors.New(...)` for invalid amounts (`<= 0`) or insufficient funds (`b.Balance < amount`) instead of crashing the program. In `RunMenu()`, `strconv.ParseFloat` checks `err != nil` so typing letters prints `"invalid amount"` and keeps the menu running.

### 5. What I changed / fixed after checking my code
- In `shapes/shapes.go`, renamed `PrintSapase()` to `PrintShapes()` so `main.go` can call it, fixed `fmt.Printf` format specifiers (`%T`, `%.2f`), and changed the triangle sides to `3, 4, 5` so the area is calculated properly instead of `0`.
- In `bank/bank.go`, updated `Deposit` and `Withdraw` to append the formatted amount string (`"Deposit: +%.2f"`) to `TransactionDate` instead of just `HoldName`, and fixed `case "3"` to use `fmt.Printf`.
