# assignment1
# Assignment 1 – Go Basics

## How to run

Requires Go 1.22 or newer.

```bash
git clone https://github.com/bayga-mk/assignment1.git
cd assignment1
go run .
```

Checks before submitting:

```bash
gofmt -l .
go vet ./...
```

## Sample sessions

### Exercise 1 – Library

```text
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
```

### Exercise 2 – Shapes

```text
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### Exercise 3 – Company

```text
=== Company ===
ID: 1 | Name: Alice | Full-time | Monthly salary: 3000.00
ID: 2 | Name: Bob | Part-time | Hourly rate: 20.00 | Hours worked: 80.00 | Total pay: 1600.00
```

### Exercise 4 – Bank

```text
> 1
Amount: 0
Error: deposit amount must be greater than 0 and finite
> 1
Amount: 500
Success. Balance: 500.00
> 2
Amount: 800
Error: insufficient balance
> 4
Deposit: 500.00 | Balance: 500.00
```
