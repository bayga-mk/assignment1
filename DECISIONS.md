1. Maps and slices
In library/library.go, the Library struct stores books in a map[string]Book because every book has a unique ID. Methods such as BorrowBook and ReturnBook can find a book directly by its ID without searching through the whole collection. In bank/bank.go, the BankAccount struct stores transactions in a slice because transactions need to be recorded in the order they happen. Using a slice for books would require searching through the collection to find an ID, while using a map for transactions would make it harder to preserve their original order.
2. Pointer receivers
The Deposit method in bank/bank.go uses a pointer receiver, *BankAccount, because it must update the original account. If it used a value receiver, changes to Balance and the transaction slice header would affect only the copied struct. Reading the code shows that both fields are modified directly inside the method. To verify this behavior at runtime, I need to deposit 100 into a new account and check that GetBalance() returns 100 and that the deposit appears in the transaction history.
3. Employee interface
In company/company.go, the Company struct stores employees in a map[uint64]Employee. Both FullTimeEmployee and PartTimeEmployee implement the GetDetails() method, so they both satisfy the Employee interface. The ListEmployees() method loops through the map and calls employee.GetDetails() for each employee. Go selects the implementation belonging to the actual employee type, so the method does not need a type switch or separate logic for full-time and part-time employees.
4. Changing the library's listing order
Currently, ListAvailableBooks() loops through the books map, which does not guarantee insertion order. To preserve that order, I would add a field called bookOrder []string to the Library struct and initialize it in NewLibrary(). When AddBook() successfully adds a new book, I would append its ID to bookOrder. Then I would change ListAvailableBooks() to iterate over bookOrder, retrieve each book from the map, and include it only if it is not borrowed. This would preserve insertion order while keeping efficient book lookup by ID.
5. Checkpoint and self-check
The source-code review shows that the library checks for duplicate book IDs and missing books, and the bank checks invalid amounts and insufficient balances before recording transactions. The 3-4-5 triangle also uses Heron's formula, which gives an area of 6 and a perimeter of 12. I consider ListAvailableBooks a clear name because it describes exactly what the method returns, while Run is less specific because it does not describe the menu action on its own. Runtime checks and peer-review feedback have not yet been confirmed, so I cannot report a completed checkpoint or a code change based on reviewer feedback. I still need to run go run . and go vet ./..., test the required cases, and record the actual results and any changes here.
## Checkpoint – week 2 practice, 19.12.2026

Baygali, SE-2531. Reviewer: Nurakhmet.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 0:07, 0 hint(s) – Zero sneaks in.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: NewLibrary
- The least clear name, and why: ListAvailableBooks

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

| Card                  | Req. | Topic                 | Result | My prediction | Did what A1 asks |
| --------------------- | ---- | --------------------- | ------ | ------------- | ---------------- |
| Same employee twice   | C4   | Maps                  | ✓      | yes           | yes              |
| Lowercase it          | P1   | Packages and names    | ✓      | –             | yes              |
| Who prints the error? | L4   | Errors and edge cases | ✓      | –             | –                |

### Recall – my code from memory

| Question                                                                       | My answer                                                        | Result |
| ------------------------------------------------------------------------------ | ---------------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                                       | ✓      |
| The exact error message when you borrow a book that does not exist.            | book B7 not found (for ID B7).                                   | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance, PrintTransactionHistory, and Run. | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Using a type switch: switch shape.(type).                        | ✓      |
| Key type and value type of the map in Company.                                 | Key: uint64, value: Employee — map[uint64]Employee.              | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)