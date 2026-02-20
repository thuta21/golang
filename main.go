package main

import "fmt"

// 1. Using `var` with explicit type
// This is useful when you want to declare a variable but might not initialize it immediately,
// or when you want to be very explicit about the data type.
var name string = "Thuta Min Thway"

// 2. Using `var` with implicit type (Type Inference)
// Go automatically figures out (infers) that 'age' is an 'int' based on the assigned value (25).
var age = 25

// 3. Using `var` without initialization
// When you declare a variable without assigning a value, Go assigns a default "zero value".
// For 'string', the zero value is an empty string (""). For numbers, it's 0. For booleans, it's false.
var address string

// --- Constants ---
// Constants are variables whose values cannot be changed after they are declared.
// The `const` keyword is used instead of `var` or `:=`.
const PI = 3.14159
const AppVersion = "1.0.0"

func main() {
	// 4. Short variable declaration (`:=`)
	// This is the most common, concise way to declare and initialize variables INSIDE a function.
	// IMPORTANT: You CANNOT use `:=` outside of a function (like at the package level/top of the file).
	country := "Myanmar"
	population := 55000000

	fmt.Println("--- Variables ---")
	fmt.Println("Name:", name)
	fmt.Println("Age:", age)
	fmt.Println("Address:", address) // Will print nothing (empty string)
	fmt.Println("Country:", country)
	fmt.Println("Population:", population)

	fmt.Println("\n--- Constants ---")
	fmt.Println("PI:", PI)
	fmt.Println("App Version:", AppVersion)

	// --- Data Types ---
	// Go is statically typed. Basic types include:
	// - string
	// - bool (true or false)
	// - Numeric: int, int8, int16, int32, int64, float32, float64
	//   (Usually, 'int' and 'float64' are your go-to numeric types)
	var isStudent bool = true
	var height float64 = 1.75 // in meters

	fmt.Println("\n--- Data Types ---")
	fmt.Printf("isStudent type: %T, value: %v\n", isStudent, isStudent) // %T prints type, %v prints value
	fmt.Printf("height type: %T, value: %v\n", height, height)

	// --- Operators ---
	fmt.Println("\n--- Operators ---")
	// Arithmetic Operators: +, -, *, /, % (modulus/remainder)
	a := 10
	b := 3
	fmt.Println("10 + 3 =", a+b)
	fmt.Println("10 % 3 =", a%b)

	// Comparison Operators: ==, !=, >, <, >=, <=
	fmt.Println("10 > 3 is", a > b)

	// Logical Operators: && (AND), || (OR), ! (NOT)
	isAdult := age >= 18
	fmt.Println("Is adult AND a student?", isAdult && isStudent)
}

// --- Comments ---
// Single-line comment starts with two forward slashes.

/*
This is a multi-line comment.
It starts with a forward slash and an asterisk,
and ends with an asterisk and a forward slash.
It is useful for writing longer documentation.
*/
