# Lesson 03: Conditions and Loops

Welcome to **Lesson 03** of the Go learning journey! 🎉

In this branch (`lesson-03/conditions`), we explore how to control the flow of our Go programs using conditions (`if/else`, `switch`) and loops (`for`).

To make it easier to understand, the code has been split into multiple files:

1. `main.go` - The entry point of our application.
2. `conditions.go` - Contains examples of `if/else` and `switch` statements.
3. `loops.go` - Contains examples of different types of `for` loops.

## 1. Conditions (`conditions.go`)

### If/Else Statements

Go's `if` statements are similar to other languages, but they don't require parentheses `()` around the condition.

- **Basic If/Else**: Executes a block of code if a condition is true, otherwise executes the `else` block.
- **If/Else If**: Used for multiple conditions.
- **If with a Short Statement**: Go allows you to declare a variable right before the condition. The variable's scope is strictly limited to the `if/else` block.

```go
if num := 10; num%2 == 0 {
    // num is only accessible in this block
}
```

### Switch Statements

`switch` statements provide a cleaner way to write long `if-else if` chains.

- **Basic Switch**: Evaluates a variable and matches it against `case` values. Notice that Go automatically breaks out of a case; you do not need a `break` keyword.
- **Multiple Values**: You can match multiple values in a single case by separating them with commas (e.g., `case "Saturday", "Sunday":`).
- **Switch without an Expression**: This acts exactly like an `if-else if-else` chain and evaluates true/false conditions directly in the cases.

## 2. Loops (`loops.go`)

Go only has **one** looping keyword: `for`. However, it can be used in several ways to achieve what other languages do with `while`, `do-while`, or `foreach`.

### Classic For Loop (C-style)

It contains an initialization, a condition, and a post-statement.

```go
for i := 1; i <= 3; i++ {
    // runs 3 times
}
```

### While Loop

To create a `while` loop, you simply omit the initialization and post-statement, leaving only the condition.

```go
counter := 1
for counter <= 3 {
    // condition only
    counter++
}
```

### For Range Loop

The `for range` loop is the idiomatic Go way to iterate over collections like Arrays, Slices, Maps, and Strings. It returns two values: the `index` and the `value` of the current item.

```go
fruits := []string{"Apple", "Banana", "Orange"}
for index, value := range fruits {
    // ...
}
```

_Note: If you don't need the index, you can discard it using the blank identifier `_`._

## How to Run

Because our code is now split across multiple files in the same `main` package, you can no longer run just `go run main.go` (it won't know about the other files).

Instead, run the whole package in the directory:

```bash
go run .
```

_(Alternatively, you can run `go run main.go conditions.go loops.go` or `go run _.go`)\*

---

_Happy Learning! Control structures are the foundation of logic in programming. Experiment with the code and move on to the next branch when you are ready!_
