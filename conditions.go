package main

import "fmt"

func demoIfElse() {
	fmt.Println("=== 1. If/Else Statements ===")
	age := 20

	// Basic if-else
	if age >= 18 {
		fmt.Println("You are an adult.")
	} else {
		fmt.Println("You are a minor.")
	}

	// if-else if-else
	score := 85
	fmt.Print("Your grade is: ")
	if score >= 90 {
		fmt.Println("A")
	} else if score >= 80 {
		fmt.Println("B")
	} else if score >= 70 {
		fmt.Println("C")
	} else {
		fmt.Println("F")
	}

	// if with a short statement
	// 'num' is only available inside this if/else block
	if num := 10; num%2 == 0 {
		fmt.Printf("%d is even.\n", num)
	} else {
		fmt.Printf("%d is odd.\n", num)
	}
	fmt.Println()
}

func demoSwitch() {
	fmt.Println("=== 2. Switch Statements ===")
	day := "Tuesday"

	// Basic switch
	fmt.Print("Today is " + day + ". ")
	switch day {
	case "Monday":
		fmt.Println("Start of the work week.")
	case "Tuesday", "Wednesday", "Thursday": // Multiple conditions in one case
		fmt.Println("Midweek days.")
	case "Friday":
		fmt.Println("TGIF!")
	case "Saturday", "Sunday":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Invalid day.")
	}

	// Switch without an expression (acts like a clean if-else if chain)
	hour := 15
	switch {
	case hour < 12:
		fmt.Println("Good morning!")
	case hour < 18:
		fmt.Println("Good afternoon!")
	default:
		fmt.Println("Good evening!")
	}
	fmt.Println()
}
