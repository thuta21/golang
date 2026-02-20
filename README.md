# Lesson 02: Variables, Constants, and Data Types

Welcome to **Lesson 02** of the Go learning journey! 🎉

In this branch, we dive into the foundational building blocks of Go: how to store data (variables and constants), the types of data you can store (data types), and how to manipulate that data (operators).

## Code Overview

The `main.go` file contains detailed, well-commented code demonstrating these concepts.

### 1. Variables

Variables are used to store data. Go provides a few ways to declare them:

- **Explicit typing with `var`**: `var name string = "Thuta Min Thway"`
  - Clearly states the type. Good for when you want to be explicit or if you might not assign a value immediately.
- **Implicit typing (Type Inference) with `var`**: `var age = 25`
  - Go is smart enough to know `25` is an `int`, so you don't have to write `int`.
- **Without Initialization**: `var address string`
  - If you don't assign a value, Go assigns a "zero value" by default (e.g., `""` for string, `0` for numbers, `false` for booleans). This prevents your program from using garbage memory data.
- **Short Variable Declaration (`:=`)**: `country := "Myanmar"`
  - This is the most common way to declare variables **inside a function**. It declares the variable and infers its type based on the value on the right side.
  - _Note: You cannot use `:=` outside of a function (e.g., at the top package level)._

### 2. Constants

Constants are like variables, but their values cannot be changed once they are defined. You use the `const` keyword.

- `const PI = 3.14159`
- They are great for fixed values like version numbers, tax rates, or mathematical constants.

### 3. Data Types

Go is statically typed, meaning variables must have a specific data type.

- **Strings**: Text (e.g., `"Hello"`)
- **Booleans**: `true` or `false`
- **Numeric**: Includes integers (`int`, `int8`, `int64`, etc.) and floating-point decimals (`float32`, `float64`). For most everyday coding, `int` and `float64` are used.

In our code, we use `fmt.Printf("%T", ...)` to print the underlying _Type_ of a given variable.

### 4. Operators

Operators let you perform actions with your data.

- **Arithmetic**: `+`, `-`, `*`, `/`, `%` (modulus/remainder)
- **Comparison**: `==` (equals), `!=` (not equals), `>`, `<`, `>=`, `<=`
- **Logical**: `&&` (AND), `||` (OR), `!` (NOT)

### 5. Comments

Comments are text ignored by the compiler, used for notes and documentation.

- `//` is used for single-line comments.
- `/* ... */` is used for multi-line comments.

## How to Run

To see the output of the code, which will print variables, types, and the results of various operations, run:

```bash
go run main.go
```

---

_Happy Learning! Move on to the next branch whenever you are ready!_
