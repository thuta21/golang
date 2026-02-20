package main

import "fmt"

func demoLoops() {
	fmt.Println("=== 3. For Loops ===")

	// 1. Classic for loop (C-style)
	// initialization; condition; post-statement
	fmt.Println("--- Classic For Loop ---")
	for i := 1; i <= 3; i++ {
		fmt.Printf("Count: %d\n", i)
	}

	// 2. While loop (Go Uses 'for' keyword for while loops too)
	fmt.Println("\n--- While Loop (using 'for') ---")
	counter := 1
	for counter <= 3 { // Only the condition
		fmt.Printf("While Count: %d\n", counter)
		counter++ // don't forget to break the condition
	}

	// Infinite loop example (commented out so it doesn't break our program)
	/*
		for {
			fmt.Println("This runs forever until 'break' is called")
			break
		}
	*/

	// 3. For Range loop
	// Used to iterate over slices, arrays, maps, strings, etc.
	fmt.Println("\n--- For Range Loop ---")
	fruits := []string{"Apple", "Banana", "Orange"} // This is a Slice (similar to a dynamic array)

	for index, value := range fruits {
		fmt.Printf("Index: %d, Value: %s\n", index, value)
	}

	// If you only need the value and not the index, you can ignore it using the blank identifier '_'
	fmt.Println("\nIterating without index:")
	for _, fruit := range fruits {
		fmt.Printf("- %s\n", fruit)
	}

	fmt.Println()
}
