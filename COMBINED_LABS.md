# NAPL Cybersecurity — Combined Laboratory Record

| Field | Details |
| :--- | :--- |
| **Student Name** | Akansh Pandey |
| **Roll Number** | `2401830006` |
| **Program** | B.Sc. (Hons.) Cybersecurity |
| **Course** | New Age Programming Languages (NAPL) |
| **Combined PDF** | [NAPL_Combined_Lab_File.pdf](./NAPL_Combined_Lab_File.pdf) |
| **Scope** | Labs 1–4 (Go), Labs 6–8 (F#), Labs 10–11 (Clojure), Labs 13–14 (Kotlin) — *Lab Assessments excluded* |

## Laboratory Index

| Lab | Language | Topic | Source Files |
| :--- | :--- | :--- | :--- |
| [Lab 1](#lab-1-introduction-to-go-variables-arithmetic--control-flow) | Go | Introduction to Go: Variables, Arithmetic & Control Flow | [`Lab 1/Test.go`](./Lab%201/Test.go) |
| [Lab 2](#lab-2-go-packages-modules-slices--maps) | Go | Go Packages, Modules, Slices & Maps | [`Lab 2/go.mod`](./Lab%202/go.mod), [`Lab 2/mathutil/add.go`](./Lab%202/mathutil/add.go), [`Lab 2/Lab2.go`](./Lab%202/Lab2.go), [`Lab 2/Lab_2.1/go.mod`](./Lab%202/Lab_2.1/go.mod), [`Lab 2/Lab_2.1/Mylib/utility.go`](./Lab%202/Lab_2.1/Mylib/utility.go), [`Lab 2/Lab_2.1/test.go`](./Lab%202/Lab_2.1/test.go), [`Lab 2/Lab_2.1/Slice/Slice.go`](./Lab%202/Lab_2.1/Slice/Slice.go), [`Lab 2/Lab_2.1/Slice/Map/map.go`](./Lab%202/Lab_2.1/Slice/Map/map.go) |
| [Lab 3](#lab-3-structs-methods--pointers-in-go) | Go | Structs, Methods & Pointers in Go | [`LAB 3/Lab3.go`](./LAB%203/Lab3.go), [`LAB 3/Question2.go`](./LAB%203/Question2.go) |
| [Lab 4](#lab-4-concurrency-goroutines--channels-error-handling--unit-testing-in-go) | Go | Concurrency (Goroutines & Channels), Error Handling & Unit Testing in Go | [`Lab 4/Lab4.go`](./Lab%204/Lab4.go), [`Lab 4/Error Handling and Unit Testing/main.go`](./Lab%204/Error%20Handling%20and%20Unit%20Testing/main.go), [`Lab 4/Error Handling and Unit Testing/main_test.go`](./Lab%204/Error%20Handling%20and%20Unit%20Testing/main_test.go) |
| [Lab 6](#lab-6-f-fundamentals-pattern-matching-recursion--string-processing) | F# | F# Fundamentals: Pattern Matching, Recursion & String Processing | [`Lab 6 FH/Marks.fsx`](./Lab%206%20FH/Marks.fsx), [`Lab 6 FH/Prime.fsx`](./Lab%206%20FH/Prime.fsx), [`Lab 6 FH/StringProcessing.fsx`](./Lab%206%20FH/StringProcessing.fsx) |
| [Lab 7](#lab-7-asynchronous-workflows--higher-order-list-functions-in-f) | F# | Asynchronous Workflows & Higher-Order List Functions in F# | [`Lab 7/Q1.fsx`](./Lab%207/Q1.fsx), [`Lab 7/Q2.fsx`](./Lab%207/Q2.fsx) |
| [Lab 8](#lab-8-object-oriented-programming--database-crud-in-f) | F# | Object-Oriented Programming & Database CRUD in F# | [`Lab 8/Q1.fsx`](./Lab%208/Q1.fsx), [`Lab 8/Q2.fsx`](./Lab%208/Q2.fsx), [`Lab 8/Q2.1.fsx`](./Lab%208/Q2.1.fsx) |
| [Lab 10](#lab-10-clojure-immutable-collections--sequence-processing) | Clojure | Clojure Immutable Collections & Sequence Processing | [`Lab 10/Q1.clj`](./Lab%2010/Q1.clj), [`Lab 10/Q2.clj`](./Lab%2010/Q2.clj) |
| [Lab 11](#lab-11-java-interoperability--exception-handling-in-clojure) | Clojure | Java Interoperability & Exception Handling in Clojure | [`Lab 11/Q1.clj`](./Lab%2011/Q1.clj), [`Lab 11/Q2.clj`](./Lab%2011/Q2.clj) |
| [Lab 13](#lab-13-kotlin-basics-control-flow-functions-lambdas--classes) | Kotlin | Kotlin Basics: Control Flow, Functions, Lambdas & Classes | [`Lab 13/Q1/Task1/task1.kt`](./Lab%2013/Q1/Task1/task1.kt), [`Lab 13/Q1/Task 2/Task2.kt`](./Lab%2013/Q1/Task%202/Task2.kt), [`Lab 13/Q1/Task 3/Task3.kt`](./Lab%2013/Q1/Task%203/Task3.kt), [`Lab 13/Q2/Q2.kt`](./Lab%2013/Q2/Q2.kt), [`Lab 13/Q3/Q3.kt`](./Lab%2013/Q3/Q3.kt) |
| [Lab 14](#lab-14-kotlin-collections-functional-pipelines--null-safety) | Kotlin | Kotlin Collections, Functional Pipelines & Null Safety | [`Lab 14/Q1.kt`](./Lab%2014/Q1.kt), [`Lab 14/Q2.kt`](./Lab%2014/Q2.kt) |

---

## Lab 1: Introduction to Go: Variables, Arithmetic & Control Flow

**Language:** Go  
**Aim / Objective:** To implement integer and floating-point arithmetic operations (addition, subtraction, multiplication) in Go using menu-driven control flow (`for` loop and `if-else` statements) with user input.

### Menu-Driven Arithmetic Operations

**File:** [`Lab 1/Test.go`](./Lab%201/Test.go)

```go
/* Declare two integer and two float variables and perform addition,
subtraction, and multiplication using integer and floating-point types. */
/*package main

import "fmt"

func main() {
	intA := 12
	intB := 4
	floatA := 10.5
	floatB := 2.5

	fmt.Println("Integer Operations:")
	fmt.Printf("%d + %d = %d\n", intA, intB, intA+intB)
	fmt.Printf("%d - %d = %d\n", intA, intB, intA-intB)
	fmt.Printf("%d * %d = %d\n", intA, intB, intA*intB)

	fmt.Println()
	fmt.Println("Floating-Point Operations:")
	fmt.Printf("%.2f + %.2f = %.2f\n", floatA, floatB, floatA+floatB)
	fmt.Printf("%.2f - %.2f = %.2f\n", floatA, floatB, floatA-floatB)
	fmt.Printf("%.2f * %.2f = %.2f\n", floatA, floatB, floatA*floatB)
}
*/
/* Accept numeric input.
Perform addition, subtraction, and multiplication using integer types.
Perform addition, subtraction, and multiplication using floating-point types.
Use if statements and loops to validate the input (reject non-numeric or out-of-range values) and handle different scenarios */

package main

import "fmt"

func main() {
	for {
		var choice int

		fmt.Println("\nChoose an option:")
		fmt.Println("1. Integer operations")
		fmt.Println("2. Floating-point operations")
		fmt.Println("3. Exit")
		fmt.Print("Enter your choice: ")

		fmt.Scan(&choice)

		if choice == 1 {
			var a, b int

			fmt.Print("Enter first integer: ")
			fmt.Scan(&a)

			fmt.Print("Enter second integer: ")
			fmt.Scan(&b)

			fmt.Println("Addition:", a+b)
			fmt.Println("Subtraction:", a-b)
			fmt.Println("Multiplication:", a*b)

		} else if choice == 2 {
			var a, b float64

			fmt.Print("Enter first number: ")
			fmt.Scan(&a)

			fmt.Print("Enter second number: ")
			fmt.Scan(&b)

			fmt.Println("Addition:", a+b)
			fmt.Println("Subtraction:", a-b)
			fmt.Println("Multiplication:", a*b)

		} else if choice == 3 {
			fmt.Println("Program ended.")
			break

		} else {
			fmt.Println("Wrong choice! Please enter 1, 2, or 3.")
		}
	}
}
```

**Sample Input:** `1 -> 12, 4 -> 2 -> 10.5, 2.5 -> 3 (Exit)`

**Execution Output:**

```text
Choose an option:
1. Integer operations
2. Floating-point operations
3. Exit
Enter your choice: 1
Enter first integer: 12
Enter second integer: 4
Addition: 16
Subtraction: 8
Multiplication: 48

Choose an option:
1. Integer operations
2. Floating-point operations
3. Exit
Enter your choice: 2
Enter first number: 10.5
Enter second number: 2.5
Addition: 13
Subtraction: 8
Multiplication: 26.25

Choose an option:
1. Integer operations
2. Floating-point operations
3. Exit
Enter your choice: 3
Program ended.
```

---

## Lab 2: Go Packages, Modules, Slices & Maps

**Language:** Go  
**Aim / Objective:** To create and import custom Go packages (`mathutil` and `Mylib`) using Go modules, and to perform CRUD operations on Go slices and maps.

### Part A: Go Module & Custom Package (`mathutil`)

**File:** [`Lab 2/go.mod`](./Lab%202/go.mod)

```text
module Lab2.go

go 1.27.0
```

### Custom Package Implementation (`mathutil/add.go`)

**File:** [`Lab 2/mathutil/add.go`](./Lab%202/mathutil/add.go)

```go
package mathutil

func Reverse(s string) string {
	runes := []rune(s)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

func CountVowels(s string) int {
	count := 0

	for _, ch := range s {
		switch ch {
		case 'a', 'e', 'i', 'o', 'u',
			'A', 'E', 'I', 'O', 'U':
			count++
		}
	}

	return count
}

func Factorial(n int) int {
	if n < 0 {
		return 0
	}

	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}

	return result
}

func Power(base, exponent int) int {
	result := 1

	for i := 0; i < exponent; i++ {
		result *= base
	}

	return result
}
```

### Main Program (`Lab2.go`)

**File:** [`Lab 2/Lab2.go`](./Lab%202/Lab2.go)

```go
package main

import (
	"fmt"

	"Lab2.go/mathutil"
)

func main() {
	text := "Hello Go"

	fmt.Println("Original:", text)
	fmt.Println("Reversed:", mathutil.Reverse(text))
	fmt.Println("Vowels:", mathutil.CountVowels(text))

	fmt.Println("Factorial of 5:", mathutil.Factorial(5))
	fmt.Println("2 raised to 5:", mathutil.Power(2, 5))
}
```

**Execution Output:**

```text
Original: Hello Go
Reversed: oG olleH
Vowels: 3
Factorial of 5: 120
2 raised to 5: 32
```

### Part B: Custom Package (`custompackage/Mylib`)

**File:** [`Lab 2/Lab_2.1/go.mod`](./Lab%202/Lab_2.1/go.mod)

```text
module custompackage

go 1.27.0
```

### Utility Package (`Mylib/utility.go`)

**File:** [`Lab 2/Lab_2.1/Mylib/utility.go`](./Lab%202/Lab_2.1/Mylib/utility.go)

```go
package mylib

import "strings"

func Reverse(s string) string {
	runes := []rune(s)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

func CountVowels(s string) int {
	count := 0
	s = strings.ToLower(s)

	for _, ch := range s {
		if strings.ContainsRune("aeiou", ch) {
			count++
		}
	}

	return count
}

func Factorial(n int) int {
	if n < 0 {
		return -1
	}

	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}

	return result
}

func Power(base, exponent int) int {
	result := 1

	for i := 0; i < exponent; i++ {
		result *= base
	}

	return result
}
```

### Main Program (`Lab_2.1/test.go`)

**File:** [`Lab 2/Lab_2.1/test.go`](./Lab%202/Lab_2.1/test.go)

```go
package main

import (
	mylib "custompackage/Mylib"
	"fmt"
)

func main() {
	str := "Hello World"

	fmt.Println("Original String:", str)
	fmt.Println("Reversed String:", mylib.Reverse(str))
	fmt.Println("Number of Vowels:", mylib.CountVowels(str))

	fmt.Println("Factorial of 5:", mylib.Factorial(5))
	fmt.Println("2 raised to power 3:", mylib.Power(2, 3))
}
```

**Execution Output:**

```text
Original String: Hello World
Reversed String: dlroW olleH
Number of Vowels: 3
Factorial of 5: 120
2 raised to power 3: 8
```

### Slice Operations (Add, Remove, Update)

**File:** [`Lab 2/Lab_2.1/Slice/Slice.go`](./Lab%202/Lab_2.1/Slice/Slice.go)

```go
package main

import "fmt"

func main() {
	students := []string{"Rahul", "Aman", "Priya"}

	fmt.Println("Original Slice:", students)

	// Add an element
	students = append(students, "Akash")
	fmt.Println("After Adding:", students)

	// Remove an element by index
	index := 1
	students = append(students[:index], students[index+1:]...)
	fmt.Println("After Removing:", students)

	// Update an element
	students[1] = "Rohit"
	fmt.Println("After Updating:", students)
}
```

**Execution Output:**

```text
Original Slice: [Rahul Aman Priya]
After Adding: [Rahul Aman Priya Akash]
After Removing: [Rahul Priya Akash]
After Updating: [Rahul Rohit Akash]
```

### Map Operations (Insert, Delete, Lookup)

**File:** [`Lab 2/Lab_2.1/Slice/Map/map.go`](./Lab%202/Lab_2.1/Slice/Map/map.go)

```go
package main

import "fmt"

func main() {
	marks := map[string]int{
		"Maths":   85,
		"Science": 90,
		"English": 78,
	}

	fmt.Println("Original Map:", marks)

	// Insert a new key-value pair
	marks["Computer"] = 95
	fmt.Println("After Inserting:", marks)

	// Delete a key-value pair
	delete(marks, "English")
	fmt.Println("After Deleting:", marks)

	// Lookup a value using its key
	value, exists := marks["Maths"]

	if exists {
		fmt.Println("Maths Marks:", value)
	} else {
		fmt.Println("Maths not found")
	}

	fmt.Println("Final Map:", marks)
}
```

**Execution Output:**

```text
Original Map: map[English:78 Maths:85 Science:90]
After Inserting: map[Computer:95 English:78 Maths:85 Science:90]
After Deleting: map[Computer:95 Maths:85 Science:90]
Maths Marks: 85
Final Map: map[Computer:95 Maths:85 Science:90]
```

---

## Lab 3: Structs, Methods & Pointers in Go

**Language:** Go  
**Aim / Objective:** To define Go structs with value and pointer receiver methods for reading/displaying records, and to demonstrate pointer dereferencing and in-place memory modification.

### Person Struct with Value & Pointer Receivers

**File:** [`LAB 3/Lab3.go`](./LAB%203/Lab3.go)

```go
package main

import "fmt"

type Person struct {
	Name   string
	Age    int
	Job    string
	Salary float64
}

func (p Person) Printdetails() {
	fmt.Printf("Name: %s\nAge: %d\nJob: %s\nSalary: %.2f\n", p.Name, p.Age, p.Job, p.Salary)
}

func (p *Person) Readinputs() {
	fmt.Print("Enter name: ")
	fmt.Scan(&p.Name)

	fmt.Print("Enter age: ")
	fmt.Scan(&p.Age)

	fmt.Print("Enter job: ")
	fmt.Scan(&p.Job)

	fmt.Print("Enter salary: ")
	fmt.Scan(&p.Salary)
}

func main() {
	var person1 Person
	var person2 Person

	fmt.Println("Person 1")
	person1.Readinputs()
	fmt.Println("Person 2")
	person2.Readinputs()

	fmt.Println("\nPerson Details")
	person1.Printdetails()
	person2.Printdetails()
}
```

**Sample Input:** `Person 1: Akansh, 20, Developer, 75000 | Person 2: Aditya, 21, Analyst, 65000`

**Execution Output:**

```text
Person 1
Enter name: Akansh
Enter age: 20
Enter job: Developer
Enter salary: 75000
Person 2
Enter name: Aditya
Enter age: 21
Enter job: Analyst
Enter salary: 65000

Person Details
Name: Akansh
Age: 20
Job: Developer
Salary: 75000.00
Name: Aditya
Age: 21
Job: Analyst
Salary: 65000.00
```

### Pointers & Dynamic Struct Allocation (`new`)

**File:** [`LAB 3/Question2.go`](./LAB%203/Question2.go)

```go
package main

import "fmt"

type student struct {
	name  string
	marks float64
	age   int
}

func modifyAge(age *int) {
	*age = 25
}

func main() {

	age := 20

	fmt.Println("Value of age:", age)
	fmt.Println("Address of age:", &age)
	fmt.Println("Value using pointer:", *(&age))

	fmt.Println("\nBefore modification:", age)

	modifyAge(&age)

	fmt.Println("After modification:", age)

	s := new(student)
	s.name = "Diwakar"
	s.marks = 85.5
	s.age = 20

	fmt.Println("\nStudent details:")
	fmt.Println("Name:", s.name)
	fmt.Println("Marks:", s.marks)
	fmt.Println("Age:", s.age)

	s.marks = 92.5

	fmt.Println("\nAfter modifying marks:")
	fmt.Println("Marks:", s.marks)
}
```

**Execution Output:**

```text
Value of age: 20
Address of age: 0x2fb0e7260e8
Value using pointer: 20

Before modification: 20
After modification: 25

Student details:
Name: Diwakar
Marks: 85.5
Age: 20

After modifying marks:
Marks: 92.5
```

---

## Lab 4: Concurrency (Goroutines & Channels), Error Handling & Unit Testing in Go

**Language:** Go  
**Aim / Objective:** To implement concurrent computations using goroutines and buffered channels, handle errors idiomatically in Go, and write automated unit tests using the `testing` package.

### Concurrent Goroutines & Channels

**File:** [`Lab 4/Lab4.go`](./Lab%204/Lab4.go)

```go
package main

import (
	"fmt"
)

type result struct {
	Operation string
	Value     int
}

func squares(n int, results chan<- result) {
	fmt.Println("square goroutine started")
	results <- result{"square", n * n}
	fmt.Println("square goroutine completed")
}
func cubes(n int, results chan<- result) {
	fmt.Println("cube goroutine started")
	results <- result{"cube", n * n * n}
	fmt.Println("cube goroutine completed")
}

func reverseDigits(n int) int {
	reversed := 0
	for n > 0 {
		reversed = reversed*10 + n%10
		n /= 10
	}
	return reversed
}

func fibonacci(n int, results chan<- result) {
	fmt.Println("Fibonacci goroutine started")
	a, b := 0, 1
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	results <- result{"Fibonacci", reverseDigits(a)}
	fmt.Println("Fibonacci goroutine completed")

}
func main() {
	const number = 6
	results := make(chan result, 3)

	go squares(number, results)
	go cubes(number, results)
	go fibonacci(number, results)

	for i := 0; i < 3; i++ {
		computed := <-results
		fmt.Printf("%s of %d = %d\n", computed.Operation, number, computed.Value)
	}
}
```

**Execution Output:**

```text
square goroutine started
square goroutine completed
square of 6 = 36
Fibonacci goroutine started
Fibonacci goroutine completed
Fibonacci of 6 = 8
cube goroutine started
cube goroutine completed
cube of 6 = 216
```

### Error Handling (`main.go`)

**File:** [`Lab 4/Error Handling and Unit Testing/main.go`](./Lab%204/Error%20Handling%20and%20Unit%20Testing/main.go)

```go
package main

import (
	"fmt"
	"math"
	"strings"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

func sqrt(n float64) (float64, error) {
	if n < 0 {
		return 0, fmt.Errorf("negative square root")
	}
	return math.Sqrt(n), nil
}

func checkInput(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("empty input")
	}
	return s, nil
}

func main() {
	fmt.Println(divide(10, 2))
	fmt.Println(divide(10, 0))
	fmt.Println(sqrt(25))
	fmt.Println(sqrt(-4))
	fmt.Println(checkInput("Hello"))
	fmt.Println(checkInput(""))
}
```

**Execution Output:**

```text
5 <nil>
0 division by zero
5 <nil>
0 negative square root
Hello <nil>
 empty input
```

### Unit Testing (`main_test.go`)

**File:** [`Lab 4/Error Handling and Unit Testing/main_test.go`](./Lab%204/Error%20Handling%20and%20Unit%20Testing/main_test.go)

```go
package main

import "testing"

func TestDivide(t *testing.T) {
	if n, err := divide(10, 2); err != nil || n != 5 {
		t.Error("Division failed")
	}
	if _, err := divide(10, 0); err == nil {
		t.Error("Expected division error")
	}
}

func TestSqrt(t *testing.T) {
	if n, err := sqrt(25); err != nil || n != 5 {
		t.Error("Square root failed")
	}
	if _, err := sqrt(-4); err == nil {
		t.Error("Expected square root error")
	}
}

func TestInput(t *testing.T) {
	if s, err := checkInput("Go"); err != nil || s != "Go" {
		t.Error("Valid input failed")
	}
	if _, err := checkInput(""); err == nil {
		t.Error("Expected empty input error")
	}
}
```

**Execution Output:**

```text
$ go test -v main.go main_test.go
=== RUN   TestDivide
--- PASS: TestDivide (0.00s)
=== RUN   TestSqrt
--- PASS: TestSqrt (0.00s)
=== RUN   TestInput
--- PASS: TestInput (0.00s)
PASS
ok  	command-line-arguments	0.371s
```

---

## Lab 6: F# Fundamentals: Pattern Matching, Recursion & String Processing

**Language:** F#  
**Aim / Objective:** To write functional F# scripts demonstrating `match` expressions with guards, tail-style recursive prime checking, and string/regex processing.

### Marks Percentage & Division Classification

**File:** [`Lab 6 FH/Marks.fsx`](./Lab%206%20FH/Marks.fsx)

```fsharp
open System

printf "Enter marks for Subject 1: "
let m1 = int (Console.ReadLine())

printf "Enter marks for Subject 2: "
let m2 = int (Console.ReadLine())

printf "Enter marks for Subject 3: "
let m3 = int (Console.ReadLine())

printf "Enter marks for Subject 4: "
let m4 = int (Console.ReadLine())

let percentage = float (m1 + m2 + m3 + m4) / 4.0

let division =
    match percentage with
    | p when p >= 60.0 -> "First Division"
    | p when p >= 50.0 -> "Second Division"
    | p when p >= 40.0 -> "Third Division"
    | _ -> "Fail"

printfn "Percentage: %.2f%%" percentage
printfn "Division: %s" division
```

**Sample Input:** `85, 78, 90, 88`

**Execution Output:**

```text
Enter marks for Subject 1: 85
Enter marks for Subject 2: 78
Enter marks for Subject 3: 90
Enter marks for Subject 4: 88
Percentage: 85.25%
Division: First Division
```

### Recursive Prime Number Checker

**File:** [`Lab 6 FH/Prime.fsx`](./Lab%206%20FH/Prime.fsx)

```fsharp
open System

let isPrime n =
    let rec check d =
        if d * d > n then true
        elif n % d = 0 then false
        else check (d + 1)

    if n < 2 then false
    else check 2

printf "Enter an integer: "
let n = int (Console.ReadLine())

if isPrime n then
    printfn "%d is Prime" n
else
    printfn "%d is Not Prime" n
```

**Sample Input:** `29`

**Execution Output:**

```text
Enter an integer: 29
29 is Prime
```

### String Reversal, Palindrome, Transformation & Email Validation

**File:** [`Lab 6 FH/StringProcessing.fsx`](./Lab%206%20FH/StringProcessing.fsx)

```fsharp

open System
open System.Text.RegularExpressions
open System.Numerics

let reverseString (s: string) =
    s.ToCharArray() |> Array.rev |> fun chars -> String(chars)

let isPalindrome (s: string) =
    let cleaned =
        s.ToLowerInvariant()
        |> Seq.filter (fun c -> not (Char.IsWhiteSpace c))
        |> Array.ofSeq
        |> fun chars -> String(chars)
    cleaned = reverseString cleaned

let transform (s: string) =
    if s <> "" && (s |> Seq.forall Char.IsLetter) then
        s.ToUpperInvariant()
    elif s <> "" && (s |> Seq.forall Char.IsDigit) then
        string (BigInteger.Parse(s) * 2I)
    else
        s

let isValidEmail (email: string) =
    Regex.IsMatch(email, @"^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$")

printfn "1. Reverse and Palindrome"
for s in ["madam"; "hello"; "level"] do
    printfn "%s | Reverse: %s | Palindrome: %b" s (reverseString s) (isPalindrome s)

printfn "\n2. String Transformation"
for s in ["hello"; "123"; "abc123"] do
    printfn "%s -> %s" s (transform s)

printfn "\n3. Email Validation"
for email in ["student@example.com"; "abc@company.co.in"; "wrong-email"] do
    printfn "%s -> %b" email (isValidEmail email)
```

**Execution Output:**

```text
1. Reverse and Palindrome
madam | Reverse: madam | Palindrome: true
hello | Reverse: olleh | Palindrome: false
level | Reverse: level | Palindrome: true

2. String Transformation
hello -> HELLO
123 -> 246
abc123 -> abc123

3. Email Validation
student@example.com -> true
abc@company.co.in -> true
wrong-email -> false
```

---

## Lab 7: Asynchronous Workflows & Higher-Order List Functions in F#

**Language:** F#  
**Aim / Objective:** To execute concurrent asynchronous workflows using `async { ... }` and `Async.Parallel`, and to process immutable lists using `List.map`, `List.filter`, and `List.fold`.

### Concurrent Async Workflows (`Async.Parallel`)

**File:** [`Lab 7/Q1.fsx`](./Lab%207/Q1.fsx)

```fsharp
open System

let task1 = async {
    printfn "Task 1 started"
    do! Async.Sleep(3000)
    printfn "Task 1 completed"
    return "Task 1 Result: Data Downloaded"
}

let task2 = async {
    printfn "Task 2 started"
    do! Async.Sleep(2000)
    printfn "Task 2 completed"
    return "Task 2 Result: File Processed"
}

let task3 = async {
    printfn "Task 3 started"
    do! Async.Sleep(1000)
    printfn "Task 3 completed"
    return "Task 3 Result: Report Generated"
}

let main = async {
    printfn "Starting all tasks concurrently..."

    let! results = Async.Parallel [task1; task2; task3]

    printfn "\nAll tasks completed!"
    printfn "\nResults:"

    results |> Array.iter (printfn "%s")
}

Async.RunSynchronously main
```

**Execution Output:**

```text
Starting all tasks concurrently...
Task 2 started
Task 1 started
Task 3 started
Task 3 completed
Task 2 completed
Task 1 completed

All tasks completed!

Results:
Task 1 Result: Data Downloaded
Task 2 Result: File Processed
Task 3 Result: Report Generated
```

### Higher-Order List Operations (`map`, `filter`, `fold`)

**File:** [`Lab 7/Q2.fsx`](./Lab%207/Q2.fsx)

```fsharp
let list1 = [1; 2; 3; 4; 5]
let list2 = [6; 7; 8; 9; 10]

printfn "Original List 1: %A" list1
printfn "Original List 2: %A" list2

let square1 = List.map (fun x -> x * x) list1
let square2 = List.map (fun x -> x * x) list2

printfn "\nList.map - Square:"
printfn "List 1: %A" square1
printfn "List 2: %A" square2

let even1 = List.filter (fun x -> x % 2 = 0) list1
let even2 = List.filter (fun x -> x % 2 = 0) list2

printfn "\nList.filter - Even Numbers:"
printfn "List 1: %A" even1
printfn "List 2: %A" even2

let sum1 = List.fold (fun acc x -> acc + x) 0 list1
let sum2 = List.fold (fun acc x -> acc + x) 0 list2

printfn "\nList.fold - Sum:"
printfn "List 1 Sum: %d" sum1
printfn "List 2 Sum: %d" sum2
```

**Execution Output:**

```text
Original List 1: [1; 2; 3; 4; 5]
Original List 2: [6; 7; 8; 9; 10]

List.map - Square:
List 1: [1; 4; 9; 16; 25]
List 2: [36; 49; 64; 81; 100]

List.filter - Even Numbers:
List 1: [2; 4]
List 2: [6; 8; 10]

List.fold - Sum:
List 1 Sum: 15
List 2 Sum: 40
```

---

## Lab 8: Object-Oriented Programming & Database CRUD in F#

**Language:** F#  
**Aim / Objective:** To implement inheritance and runtime polymorphism in F# using abstract members and overrides, and to perform CRUD operations against SQLite and MongoDB databases.

### Inheritance & Polymorphism (`Shape`, `Circle`, `Rectangle`)

**File:** [`Lab 8/Q1.fsx`](./Lab%208/Q1.fsx)

```fsharp
type Shape() =
    abstract member Area : unit -> float
    default this.Area() = 0.0

type Circle(radius: float) =
    inherit Shape()

    override this.Area() =
        3.14 * radius * radius

type Rectangle(length: float, width: float) =
    inherit Shape()

    override this.Area() =
        length * width

let circle = Circle(5.0)
let rectangle = Rectangle(10.0, 4.0)

printfn "Area of Circle: %.2f" (circle.Area())
printfn "Area of Rectangle: %.2f" (rectangle.Area())

let shapes: Shape list =
    [ circle :> Shape
      rectangle :> Shape ]

printfn "\nDemonstrating Polymorphism:"

for shape in shapes do
    printfn "Area: %.2f" (shape.Area())
```

**Execution Output:**

```text
Area of Circle: 78.50
Area of Rectangle: 40.00

Demonstrating Polymorphism:
Area: 78.50
Area: 40.00
```

### SQLite CRUD Operations (`Microsoft.Data.Sqlite`)

**File:** [`Lab 8/Q2.fsx`](./Lab%208/Q2.fsx)

```fsharp

#r "nuget: Microsoft.Data.Sqlite"

open Microsoft.Data.Sqlite

let connection =
    new SqliteConnection("Data Source=students.db")

connection.Open()

let execute sql =
    use cmd = new SqliteCommand(sql, connection)
    cmd.ExecuteNonQuery() |> ignore

let readStudents () =
    use cmd = new SqliteCommand("SELECT * FROM Students", connection)
    use reader = cmd.ExecuteReader()

    printfn "\nStudent Records:"

    while reader.Read() do
        printfn "ID: %d, Name: %s, Age: %d"
            (reader.GetInt32(0))
            (reader.GetString(1))
            (reader.GetInt32(2))

execute """
CREATE TABLE IF NOT EXISTS Students (
    Id INTEGER PRIMARY KEY,
    Name TEXT,
    Age INTEGER
)
"""

execute "DELETE FROM Students"

execute """
INSERT INTO Students (Id, Name, Age)
VALUES (1, 'Akansh', 20)
"""

printfn "After CREATE:"
readStudents()

printfn "\nAfter READ:"
readStudents()

execute """
UPDATE Students
SET Name = 'Rahul', Age = 21
WHERE Id = 1
"""

printfn "\nAfter UPDATE:"
readStudents()

execute "DELETE FROM Students WHERE Id = 1"

printfn "\nAfter DELETE:"
readStudents()

connection.Close()
```

**Execution Output:**

```text
After CREATE:

Student Records:
ID: 1, Name: Akansh, Age: 20

After READ:

Student Records:
ID: 1, Name: Akansh, Age: 20

After UPDATE:

Student Records:
ID: 1, Name: Rahul, Age: 21

After DELETE:

Student Records:
```

### MongoDB CRUD Operations (`MongoDB.Driver`)

**File:** [`Lab 8/Q2.1.fsx`](./Lab%208/Q2.1.fsx)

```fsharp

#r "nuget: MongoDB.Driver"

open MongoDB.Driver
open MongoDB.Bson

let client = MongoClient("mongodb://localhost:27017")

let database = client.GetDatabase("FSharpCRUD")

let collection =
    database.GetCollection<BsonDocument>("Students")

let filter =
    Builders<BsonDocument>.Filter.Eq("_id", BsonInt32(1))

let readStudents () =
    let students = collection.Find(FilterDefinition<BsonDocument>.Empty).ToList()

    printfn "\nStudent Records:"

    for student in students do
        printfn "%s" (student.ToJson())

collection.DeleteOne(filter) |> ignore

let student = BsonDocument()
student.Add("_id", BsonInt32(1))
student.Add("name", BsonString("Akansh"))
student.Add("age", BsonInt32(20))

collection.InsertOne(student)

printfn "After CREATE:"
readStudents()

printfn "\nAfter READ:"
readStudents()

let update =
    Builders<BsonDocument>.Update
        .Set("name", BsonString("Rahul"))
        .Set("age", BsonInt32(21))

collection.UpdateOne(filter, update) |> ignore

printfn "\nAfter UPDATE:"
readStudents()

collection.DeleteOne(filter) |> ignore

printfn "\nAfter DELETE:"
readStudents()
```

*Expected output when a local MongoDB instance is running on mongodb://localhost:27017.*

**Execution Output:**

```text
After CREATE:

Student Records:
{ "_id" : 1, "name" : "Akansh", "age" : 20 }

After READ:

Student Records:
{ "_id" : 1, "name" : "Akansh", "age" : 20 }

After UPDATE:

Student Records:
{ "_id" : 1, "name" : "Rahul", "age" : 21 }

After DELETE:

Student Records:
```

---

## Lab 10: Clojure Immutable Collections & Sequence Processing

**Language:** Clojure  
**Aim / Objective:** To demonstrate persistent immutable data structures in Clojure (lists, vectors, maps, sets) and functional sequence pipelines using `map`, `filter`, `reduce`, `take`, `drop`, and the thread-last macro (`->>`).

### Immutable Collections (List, Vector, Map, Set)

**File:** [`Lab 10/Q1.clj`](./Lab%2010/Q1.clj)

```clojure
(ns immutable)

(println "----- LIST OPERATIONS -----")

(def my-list '(10 20 30 40))

(println "Original List:" my-list)
(println "First Element:" (first my-list))
(println "Rest of List:" (rest my-list))

(def new-list (conj my-list 5))

(println "Original List after conj:" my-list)
(println "New List after conj:" new-list)


(println "\n----- VECTOR OPERATIONS -----")

(def my-vector [10 20 30 40])

(println "Original Vector:" my-vector)

(def new-vector (conj my-vector 50))

(println "New Vector after conj:" new-vector)
(println "Element at Index 2:" (get my-vector 2))
(println "Count of Elements:" (count my-vector))

(println "Original Vector:" my-vector)


(println "\n----- MAP OPERATIONS -----")

(def my-map {:name "Rahul" :age 20 :course "Cybersecurity"})

(println "Original Map:" my-map)

(def new-map (assoc my-map :city "Delhi"))

(println "New Map after assoc:" new-map)

(def updated-map (dissoc my-map :age))

(println "New Map after dissoc:" updated-map)
(println "Value of name:" (get my-map :name))

(println "Original Map:" my-map)


(println "\n----- SET OPERATIONS -----")

(def my-set #{10 20 30 40})

(println "Original Set:" my-set)

(def new-set (conj my-set 50))

(println "New Set after conj:" new-set)

(def updated-set (disj my-set 20))

(println "New Set after disj:" updated-set)

(println "Contains 30:" (contains? my-set 30))

(println "Original Set:" my-set)
```

**Execution Output:**

```text
----- LIST OPERATIONS -----
Original List: (10 20 30 40)
First Element: 10
Rest of List: (20 30 40)
Original List after conj: (10 20 30 40)
New List after conj: (5 10 20 30 40)

----- VECTOR OPERATIONS -----
Original Vector: [10 20 30 40]
New Vector after conj: [10 20 30 40 50]
Element at Index 2: 30
Count of Elements: 4
Original Vector: [10 20 30 40]

----- MAP OPERATIONS -----
Original Map: {:name Rahul, :age 20, :course Cybersecurity}
New Map after assoc: {:name Rahul, :age 20, :course Cybersecurity, :city Delhi}
New Map after dissoc: {:name Rahul, :course Cybersecurity}
Value of name: Rahul
Original Map: {:name Rahul, :age 20, :course Cybersecurity}

----- SET OPERATIONS -----
Original Set: #{20 40 30 10}
New Set after conj: #{20 50 40 30 10}
New Set after disj: #{40 30 10}
Contains 30: true
Original Set: #{20 40 30 10}
```

### Sequence Transformations & Threading Macro (`->>`)

**File:** [`Lab 10/Q2.clj`](./Lab%2010/Q2.clj)

```clojure
(ns sequence)

(def list1 [1 2 3 4 5])
(def list2 [6 7 8 9 10])

(println "----- ORIGINAL COLLECTIONS -----")
(println "Collection 1:" list1)
(println "Collection 2:" list2)

(println "\n----- MAP: SQUARE EACH ELEMENT -----")
(println "List 1:" (map #(* % %) list1))
(println "List 2:" (map #(* % %) list2))

(println "\n----- FILTER: EVEN NUMBERS -----")
(println "List 1:" (filter even? list1))
(println "List 2:" (filter even? list2))

(println "\n----- REDUCE: SUM OF ELEMENTS -----")
(println "List 1 Sum:" (reduce + list1))
(println "List 2 Sum:" (reduce + list2))

(println "\n----- TAKE AND DROP -----")
(println "Take first 3 from List 1:" (take 3 list1))
(println "Drop first 3 from List 1:" (drop 3 list1))

(println "Take first 4 from List 2:" (take 4 list2))
(println "Drop first 4 from List 2:" (drop 4 list2))

(println "\n----- THREADING MACRO (->>) -----")

(def result1
  (->> list1
       (filter even?)
       (map #(* % %))
       (reduce +)))

(def result2
  (->> list2
       (filter even?)
       (map #(* % %))
       (reduce +)))

(println "List 1: Sum of squares of even numbers:" result1)
(println "List 2: Sum of squares of even numbers:" result2)
```

**Execution Output:**

```text
----- ORIGINAL COLLECTIONS -----
Collection 1: [1 2 3 4 5]
Collection 2: [6 7 8 9 10]

----- MAP: SQUARE EACH ELEMENT -----
List 1: (1 4 9 16 25)
List 2: (36 49 64 81 100)

----- FILTER: EVEN NUMBERS -----
List 1: (2 4)
List 2: (6 8 10)

----- REDUCE: SUM OF ELEMENTS -----
List 1 Sum: 15
List 2 Sum: 40

----- TAKE AND DROP -----
Take first 3 from List 1: (1 2 3)
Drop first 3 from List 1: (4 5)
Take first 4 from List 2: (6 7 8 9)
Drop first 4 from List 2: (10)

----- THREADING MACRO (->>) -----
List 1: Sum of squares of even numbers: 20
List 2: Sum of squares of even numbers: 200
```

---

## Lab 11: Java Interoperability & Exception Handling in Clojure

**Language:** Clojure  
**Aim / Objective:** To interoperate with Java standard library classes (`Math`, `System`, `ArrayList`, `HashMap`) from Clojure, and to handle built-in and custom `ex-info` exceptions using `try`/`catch`/`finally`.

### Java Interoperability (`ArrayList`, `HashMap`, `Math`, `System`)

**File:** [`Lab 11/Q1.clj`](./Lab%2011/Q1.clj)

```clojure

(ns java-interoperability
  (:import [java.util ArrayList HashMap]))

(println "Absolute Value:" (Math/abs -25))
(println "Current Time:" (System/currentTimeMillis))

(def list1 (new ArrayList))
(def map1 (new HashMap))

(.add list1 "Apple")
(.add list1 "Mango")
(.put map1 "Name" "Akansh")
(.put map1 "Age" 18)

(println "Java ArrayList:" list1)
(println "Java HashMap:" map1)

(def clj-list [1 2 3 4])
(def java-list (java.util.ArrayList. clj-list))

(println "Clojure to Java:" java-list)

(def converted-list (vec java-list))
(println "Java to Clojure:" converted-list)
```

**Execution Output:**

```text
Absolute Value: 25
Current Time: 1796012489880
Java ArrayList: #object[java.util.ArrayList 0x76b0ae1b [Apple, Mango]]
Java HashMap: #object[java.util.HashMap 0x6105f8a3 {Age=18, Name=Akansh}]
Clojure to Java: #object[java.util.ArrayList 0x64d7b720 [1, 2, 3, 4]]
Java to Clojure: [1 2 3 4]
```

### Exception Handling (`try` / `catch` / `finally` / `ex-info`)

**File:** [`Lab 11/Q2.clj`](./Lab%2011/Q2.clj)

```clojure

(defn my-error []
  (throw (ex-info "Custom Error" {:type :error})))

(try
  (/ 10 0)
  (catch ArithmeticException e
    (println "Arithmetic Error"))
  (finally
    (println "First block completed")))

(try
  (.length nil)
  (catch NullPointerException e
    (println "Null Pointer Error"))
  (finally
    (println "Second block completed")))

(try
  (my-error)
  (catch clojure.lang.ExceptionInfo e
    (println "Custom Error:" (ex-message e))
    (println "Error Data:" (ex-data e))
    (println "Program recovered"))
  (finally
    (println "Third block completed")))
```

**Execution Output:**

```text
Arithmetic Error
First block completed
Null Pointer Error
Second block completed
Custom Error: Custom Error
Error Data: {:type :error}
Program recovered
Third block completed
```

---

## Lab 13: Kotlin Basics: Control Flow, Functions, Lambdas & Classes

**Language:** Kotlin  
**Aim / Objective:** To build Kotlin programs demonstrating `when` expressions, digit manipulation, default/named/vararg/higher-order functions, and object-oriented classes.

### Q1 — Task 1: Hello Kotlin

**File:** [`Lab 13/Q1/Task1/task1.kt`](./Lab%2013/Q1/Task1/task1.kt)

```kotlin
fun main() {
    println("Hello Kotlin!!!")
}
```

**Execution Output:**

```text
Hello Kotlin!!!
```

### Q1 — Task 2: Department Bonus Calculator (`when` Expression)

**File:** [`Lab 13/Q1/Task 2/Task2.kt`](./Lab%2013/Q1/Task%202/Task2.kt)

```kotlin
// Task2.kt
fun main() {
    print("Enter department code (IT / HR / FIN / SALES): ")
    val deptCode = readln().trim().uppercase()

    print("Enter years of experience: ")
    val years = readln().trim().toIntOrNull()
    if (years == null) {
        println("Invalid years input.")
        return
    }

    print("Enter base salary: ")
    val salary = readln().trim().toDoubleOrNull()
    if (salary == null) {
        println("Invalid salary input.")
        return
    }

    // `when` is used as an expression: it returns the bonus rate (as a fraction)
    val bonusRate = when (deptCode) {
        "IT"    -> if (years > 5) 0.20 else 0.10   // IT  : >5 yrs -> 20%, otherwise 10%
        "HR"    -> if (years > 3) 0.15 else 0.08   // HR  : >3 yrs -> 15%, otherwise 8%
        "FIN"   -> if (years > 4) 0.18 else 0.09   // FIN : >4 yrs -> 18%, otherwise 9%
        "SALES" -> if (years > 2) 0.12 else 0.05   // SALES: >2 yrs -> 12%, otherwise 5%
        else    -> 0.10                            // All other departments -> 10%
    }

    val bonus = salary * bonusRate

    println("-------------------------------------")
    println("Department        : $deptCode")
    println("Years of experience: $years")
    println("Bonus rate        : ${(bonusRate * 100).toInt()}%")
    println("Base salary       : ${"%.2f".format(salary)}")
    println("Bonus amount      : ${"%.2f".format(bonus)}")
}
```

**Sample Input:** `IT, 6, 50000`

**Execution Output:**

```text
Enter department code (IT / HR / FIN / SALES): IT
Enter years of experience: 6
Enter base salary: 50000
-------------------------------------
Department        : IT
Years of experience: 6
Bonus rate        : 20%
Base salary       : 50000.00
Bonus amount      : 10000.00
```

### Q1 — Task 3: Digit Count & Average Calculator

**File:** [`Lab 13/Q1/Task 3/Task3.kt`](./Lab%2013/Q1/Task%203/Task3.kt)

```kotlin
import kotlin.math.abs

fun main() {
    print("Enter an integer: ")
    val input = readln().trim()

    val number = input.toLongOrNull()
    if (number == null) {
        println("Invalid integer input.")
        return
    }

    // Convert to absolute value, then to its individual digits
    val digits = abs(number).toString().map { it.digitToInt() }
    val average = digits.average()

    println("Number          : $number")
    println("Digits          : ${digits.joinToString(", ")}")
    println("Digit count     : ${digits.size}")
    println("Average of digits: ${"%.2f".format(average)}")
}
```

**Sample Input:** `45678`

**Execution Output:**

```text
Enter an integer: 45678
Number          : 45678
Digits          : 4, 5, 6, 7, 8
Digit count     : 5
Average of digits: 6.00
```

### Q2: Default Parameters, Named Arguments, `vararg` & Higher-Order Functions

**File:** [`Lab 13/Q2/Q2.kt`](./Lab%2013/Q2/Q2.kt)

```kotlin
fun printEmployeeDetails(
    name: String, 
    age: Int = 25, 
    department: String = "IT" 
) {
    println("Name: $name | Age: $age | Dept: $department")
}

fun printNumbers(vararg numbers: Int) {
    print("Received numbers: ")
    for (num in numbers) {
        print("$num ")
    }
    println() 
}

fun applyFunctionToList(numbers: List<Int>, operation: (Int) -> Int): List<Int> {
    val resultList = mutableListOf<Int>()
    for (num in numbers) {
        resultList.add(operation(num)) 
    }
    return resultList
}

fun main() {
    println("--- (1) Function with Default Parameters ---")
    print("Without defaults: ")
    printEmployeeDetails("Alice")
    
    print("With defaults:    ")
    printEmployeeDetails("Bob", 30, "Finance")

    println("\n--- (2) Function using Named Arguments ---")
    print("Out of order:     ")
    printEmployeeDetails(department = "HR", name = "Charlie")

    println("\n--- (3) Function with vararg ---")
    printNumbers(10, 20, 30, 40, 50)
    printNumbers(1, 2)

    println("\n--- (4) Higher-Order Function (Lambdas) ---")
    val baseNumbers = listOf(1, 2, 3, 4, 5)
    println("Original list: $baseNumbers")

    val doubledList = applyFunctionToList(baseNumbers) { it * 2 }
    println("Doubled list:  $doubledList")

    val squaredList = applyFunctionToList(baseNumbers) { it * it }
    println("Squared list:  $squaredList")
}
```

**Execution Output:**

```text
--- (1) Function with Default Parameters ---
Without defaults: Name: Alice | Age: 25 | Dept: IT
With defaults:    Name: Bob | Age: 30 | Dept: Finance

--- (2) Function using Named Arguments ---
Out of order:     Name: Charlie | Age: 25 | Dept: HR

--- (3) Function with vararg ---
Received numbers: 10 20 30 40 50 
Received numbers: 1 2 

--- (4) Higher-Order Function (Lambdas) ---
Original list: [1, 2, 3, 4, 5]
Doubled list:  [2, 4, 6, 8, 10]
Squared list:  [1, 4, 9, 16, 25]
```

### Q3: `Student` Class with Encapsulation & Input/Output Methods

**File:** [`Lab 13/Q3/Q3.kt`](./Lab%2013/Q3/Q3.kt)

```kotlin
class Student(
    private var rollNo: Int,
    private var name: String,
    private var course: String,
    private var percentage: Double
) {
    fun readData() {
        print("Enter Roll No: ")
        rollNo = readln().trim().toIntOrNull() ?: 0
        
        print("Enter Name: ")
        name = readln().trim()
        
        print("Enter Course: ")
        course = readln().trim()
        
        print("Enter Percentage: ")
        percentage = readln().trim().toDoubleOrNull() ?: 0.0
    }

    fun displayData() {
        println("-----------------------------------")
        println("Student Details:")
        println("Roll No    : $rollNo")
        println("Name       : $name")
        println("Course     : $course")
        println("Percentage : $percentage%")
        println("-----------------------------------")
    }
}

fun main() {
    println("--- Student 1 Setup ---")
    val student1 = Student(0, "", "", 0.0)
    student1.readData()
    
    println("\n--- Student 2 Setup ---")
    val student2 = Student(0, "", "", 0.0)
    student2.readData()

    println("\n=== Displaying Student Data ===")
    student1.displayData()
    student2.displayData()
}
```

**Sample Input:** `101, Akansh Pandey, B.Sc Cybersecurity, 91.5 | 102, Aditya, B.Sc Cybersecurity, 85.0`

**Execution Output:**

```text
--- Student 1 Setup ---
Enter Roll No: 101
Enter Name: Akansh Pandey
Enter Course: B.Sc Cybersecurity
Enter Percentage: 91.5

--- Student 2 Setup ---
Enter Roll No: 102
Enter Name: Aditya
Enter Course: B.Sc Cybersecurity
Enter Percentage: 85.0

=== Displaying Student Data ===
-----------------------------------
Student Details:
Roll No    : 101
Name       : Akansh Pandey
Course     : B.Sc Cybersecurity
Percentage : 91.5%
-----------------------------------
-----------------------------------
Student Details:
Roll No    : 102
Name       : Aditya
Course     : B.Sc Cybersecurity
Percentage : 85.0%
-----------------------------------
```

---

## Lab 14: Kotlin Collections, Functional Pipelines & Null Safety

**Language:** Kotlin  
**Aim / Objective:** To work with Kotlin read-only and mutable collections (`List`, `Set`, `Map`), functional operations (`map`, `filter`, `reduce`, `sortedBy`, `groupBy`), and null-safety operators (`?.`, `?:`, `!!`).

### Q1: Collections, Functional Operations, Sorting & Grouping

**File:** [`Lab 14/Q1.kt`](./Lab%2014/Q1.kt)

```kotlin
data class Student(val name: String, val percentage: Int)

fun main() {

    val list = listOf("Akansh", "Aditya", "Hrishit")
    println("Read-only List: $list")
    println(list.contains("Akansh"))
    println(list.get(0))

    val mList = mutableListOf("Akansh", "Aditya", "Hrishit")
    mList.add("Kartikey")
    mList.remove("Aditya")
    println("Mutable List: $mList")
    println(mList.contains("Hrishit"))
    println(mList.get(1))

    val set = setOf("Akansh", "Aditya", "Adam")
    println("\nRead-only Set: $set")
    println(set.contains("Adam"))

    val mSet = mutableSetOf("Akansh", "Aditya", "Adam")
    mSet.add("Kartikey")
    mSet.remove("Aditya")
    println("Mutable Set: $mSet")
    println(mSet.contains("Kartikey"))

    val map = mapOf(1 to "Akansh", 2 to "Aditya")
    println("\nRead-only Map: $map")
    println(map.containsKey(1))
    println(map.get(2))

    val mMap = mutableMapOf(1 to "Akansh", 2 to "Aditya")
    mMap.put(3, "Hrishit")
    mMap.remove(2)
    println("Mutable Map: $mMap")
    println(mMap.containsKey(3))
    println(mMap.get(3))

    val numbers = listOf(1, 2, 3, 4, 5)

    println("\nOriginal List: $numbers")

    val mapped = numbers.map { it * 2 }
    println("Map: $mapped")

    val filtered = mapped.filter { it > 5 }
    println("Filter: $filtered")

    val reduced = filtered.reduce { a, b -> a + b }
    println("Reduce: $reduced")

    val students = listOf(
        Student("Akansh", 95),
        Student("Aditya", 80),
        Student("Hrishit", 70),
        Student("Kartikey", 85),
        Student("Adam", 65)
    )

    println("\nAscending Order:")
    println(students.sortedBy { it.percentage })

    println("\nDescending Order:")
    println(students.sortedByDescending { it.percentage })

    println("\nGrouped Students:")
    println(students.groupBy {
        if (it.percentage >= 75) "Distinction" else "Others"
    })
}
```

**Execution Output:**

```text
Read-only List: [Akansh, Aditya, Hrishit]
true
Akansh
Mutable List: [Akansh, Hrishit, Kartikey]
true
Hrishit

Read-only Set: [Akansh, Aditya, Adam]
true
Mutable Set: [Akansh, Adam, Kartikey]
true

Read-only Map: {1=Akansh, 2=Aditya}
true
Aditya
Mutable Map: {1=Akansh, 3=Hrishit}
true
Hrishit

Original List: [1, 2, 3, 4, 5]
Map: [2, 4, 6, 8, 10]
Filter: [6, 8, 10]
Reduce: 24

Ascending Order:
[Student(name=Adam, percentage=65), Student(name=Hrishit, percentage=70), Student(name=Aditya, percentage=80), Student(name=Kartikey, percentage=85), Student(name=Akansh, percentage=95)]

Descending Order:
[Student(name=Akansh, percentage=95), Student(name=Kartikey, percentage=85), Student(name=Aditya, percentage=80), Student(name=Hrishit, percentage=70), Student(name=Adam, percentage=65)]

Grouped Students:
{Distinction=[Student(name=Akansh, percentage=95), Student(name=Aditya, percentage=80), Student(name=Kartikey, percentage=85)], Others=[Student(name=Hrishit, percentage=70), Student(name=Adam, percentage=65)]}
```

### Q2: Null Safety (`?.`, `?:`, `!!`)

**File:** [`Lab 14/Q2.kt`](./Lab%2014/Q2.kt)

```kotlin
fun main() {

    val name: String = "Akansh"
    val student: String? = null

    println("Non-nullable: $name")
    println("Nullable: $student")

    println("Safe Call: ${student?.length}")

    val result = student ?: "Aditya"
    println("Elvis Operator: $result")

    try {
        println(student!!.length)
    } catch (e: NullPointerException) {
        println("NullPointerException caught")
    }
}
```

**Execution Output:**

```text
Non-nullable: Akansh
Nullable: null
Safe Call: null
Elvis Operator: Aditya
NullPointerException caught
```
