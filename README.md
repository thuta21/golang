# Lesson 01: Hello, World in Go

Welcome to **Lesson 01** of the Go learning journey! 🎉

This branch (`lesson-01/hello,world`) covers the fundamental starting point of any programming language: the classic "Hello, World!" program.

## Objective

The goal of this lesson is to understand the basic structure of a Go program and how to execute it.

## Code Overview

In this branch, we have a single Go file `main.go`:

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
```

### Key Concepts:

1. `package main`: Defines an executable program rather than a library. The `main` package is required for the code to run as a standalone application.
2. `import "fmt"`: Imports the "format" package from the Go standard library, which contains functions for formatting text, including printing to the console.
3. `func main()`: The entry point of the Go program. When you run the code, execution starts here.
4. `fmt.Println`: A function from the `fmt` package used to print a line of text to the standard output.

## How to Run

To run this program, open your terminal in the project directory and execute the following command:

```bash
go run main.go
```

You should see the output:

```text
Hello, World!
```

---

_Happy Learning! Move on to the next branch (e.g. `lesson02`) whenever you are ready, and we will update the README accordingly._
