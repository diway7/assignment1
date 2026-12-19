## Checkpoint – week 2 practice, 20.12.2026

diana, se-2506. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 2, ~ 4, ✗ 0), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: How many are out? – 3/3 tests in 0:22.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                               |
| --- | -------------------- | ------ | ------------------------------------------------------------------------------------------------------------------ |
| 1   | go run, menu, go vet | Passed | Ran go vet ./... (empty output) and go run . inside the module folder; opened the top menu items and exited with 0 |
| 2   | Library errors       | Passed | Added B1, then tried B1 again (refused with error); tried to borrow X9 (refused with error).                       |
| 3   | Shapes 3-4-5         | Passed | Ran Shapes and verified the 3-4-5 triangle prints area 6.00 and perimeter 12.00                                    |
| 4   | Bank edge cases      | Passed | Tried deposit 0 (refused), deposited 100, tried withdraw 150 (refused); history showed only the 100 deposit.       |

- The clearest name, and why: Clearest name: ListAvailableBooks — immediately shows it returns/lists books that are not borrowed.
- The least clear name, and why: b

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                    | Req. | Topic              | Result | My prediction or written answer                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Did what A1 asks |
| ----------------------- | ---- | ------------------ | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------- |
| Which GetDetails?       | C5   | Interfaces         | ~      | In ListEmployees (in company.go), the map stores values of the Employee interface type, which declares GetDetails(). When the loop calls e.GetDetails(), Go uses dynamic dispatch at runtime to invoke the matching method on the concrete type (FullTimeEmployee or PartTimeEmployee). If I write e.MonthlySalary inside the loop and run go build, the compiler fails with e.MonthlySalary undefined (type Employee has no field or method MonthlySalary) because the interface only exposes its declared methods, not struct-specific fields. | yes              |
| Same employee twice     | C4   | Maps               | ~      | If I add employee ID 1 twice, the program prints: "Employee with ID 1 already exists". The key type of my company map is uint64 and the value type is Employee                                                                                                                                                                                                                                                                                                      | yes              |
| 3-4-5                   | S2   | Interfaces         | ✓      | Triangle: area=6.00, perimeter=12.00 Triangle (3, 4, 5): Area = 6.00, Perimeter = 12.00 Area: 6, Perimeter: 12                                                                                                                                                                                                                                                                                                                                                                                                                                   | yes              |
| Why a map, why a slice? | L2   | Maps               | ~      | In library.go, FindBook (or BorrowBook) uses a map lookup like book, ok := l.books[id] for O(1) access by ID; swapping to a slice would force a linear scan and lose built-in key uniqueness. In account.go, Deposit / PrintHistory appends transactions with a.history = append(a.history, tx) to preserve chronological order; swapping to a map would require synthetic keys and break ordered iteration.                                                                                                                                     | yes              |
| Lowercase it            | P1   | Packages and names | ✓      | If I rename NewLibrary to newLibrary in the library package file (where NewLibrary is defined) and run go build, compilation fails because main.go calls library.NewLibrary(). In Go, starting an identifier with a lowercase letter makes it unexported, so packages outside library cannot reference library.newLibrary. After checking the compiler error, I undo the rename so main.go can keep constructing the library with library.NewLibrary().                                                                                          | –                |
| Forget make             | L2   | Maps               | ~      | If I change NewLibrary in the library package to return &Library{} without make(...), l.books starts as a nil map. When AddBook runs, the existence check if _, exists := l.books[b.ID]; exists still succeeds without panicking, but the assignment l.books[b.ID] = b triggers a runtime panic (assignment to entry in nil map). After checking the panic, I undo the change so NewLibrary keeps books: make(map[string]Book)                                                                                                                   | –                |

### Bug forecast – on my own

| Bug                | My forecast                                                                                                                                                                                                                                                                                                                     | What I saw                                                                                                                                                                                                                                                                                                                                             | Result |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------ |
| Circle confusion   | The program will still compile and pass go vet. In menu option 2 (Shapes), shapes.Run() will print shapes.Circle with area:   6.28 instead of 3.14, matching its perimeter:   6.28; Rectangle, Square, and Triangle stay unchanged.                                                                                             | go run . compiled and go vet ./... returned no errors/warnings. In option 2 (Shapes), shapes.Run() printed shapes.Circle with area:   6.28 and perimeter:   6.28 (matching the forecast), while Rectangle, Square, and Triangle stayed unchanged                                                                                                       | ✓      |
| Upside-down list   | The program will still compile and pass go vet. In menu option 1 (Library) -> 4 (List Available), ListAvailableBooks will return borrowed books instead of available ones (or No available books. if none are borrowed), hiding books that are actually free.                                                                   | go run . compiled and go vet ./... returned no errors or warnings. In option 1 (Library) -> 4 (List Available), ListAvailableBooks returned borrowed books instead of available ones (matching the forecast), while free books were omitted.                                                                                                           | ✓      |
| Friendly overdraft | The program will still compile and pass go vet. In menu option 4 (Bank) -> 2 (Withdraw), changing the check to amount > b.Balance+100 will allow withdrawing up to 100 more than b.Balance (pushing Balance negative instead of returning insufficient funds), which shows up in option 3 (Balance) and 4 (Transaction history) | go run . compiled and go vet ./... returned no errors or warnings. In menu option 4 (Bank) -> 2 (Withdraw), changing the check to amount > b.Balance+100 allowed withdrawing up to 100 more than b.Balance (matching the forecast), pushing Balance negative in option 3 (Balance) and recording the overdraft entry in option 4 (Transaction history) | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                      | Result |
| ------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | transactions ([]string)                                                                        | ✓      |
| The exact error message when you borrow a book that does not exist.            | book %s not found                                                                              | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance, Transactions, Run (all methods on BankAccount use *BankAccount) | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Using fmt.Printf with the %T verb (%-10T) on each Shape in the slice                           | ✓      |
| Key type and value type of the map in Company.                                 | Key: uint64, Value: Employee (map[uint64]Employee)                                             | ✓      |

### To revise before the Defence Quiz

- Maps – Lecture 1: comma ok, nil map, iteration order is not fixed.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)