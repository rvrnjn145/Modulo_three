package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) > 1 {
		// If command line arguments are provided, process them
		for _, arg := range os.Args[1:] {
			fmt.Printf("\n=== Processing input: %s ===\n", arg)

			// Standard implementation
			fmt.Println("\n--- Standard Implementation ---")
			result, err := ModThree(arg)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("ModThree(\"%s\") = %d\n", arg, result)
			}

			// Advanced implementation
			fmt.Println("\n--- Advanced Implementation ---")
			result, err = ModThreeAdvanced(arg)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("ModThreeAdvanced(\"%s\") = %d\n", arg, result)
			}
		}
		return
	}

	// Default demonstration
	fmt.Println("=== Modulo Three Exercise - Go Implementation ===")
	fmt.Println()

	// Run standard demo
	runStandardDemo()

	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println()

	// Run advanced demo
	DemoAdvanced()

	fmt.Println()
	fmt.Println("=== Interactive Examples ===")
	fmt.Println()

	// Show step-by-step examples
	examples := []string{"110", "1010", "1101", "1111"}

	for _, example := range examples {
		fmt.Printf("\n--- Detailed trace for \"%s\" ---\n", example)
		fmt.Println("Standard Implementation:")
		ModThreeWithTrace(example)

		fmt.Println("\nAdvanced Implementation:")
		ModThreeAdvancedWithTrace(example)
		fmt.Println()
	}

	fmt.Println("=== Usage ===")
	fmt.Println("To test specific inputs, run:")
	fmt.Println("  go run *.go <binary_string1> <binary_string2> ...")
	fmt.Println("Example:")
	fmt.Println("  go run *.go 1101 1110 1111")
	fmt.Println()
	fmt.Println("To run tests:")
	fmt.Println("  go test -v")
	fmt.Println()
	fmt.Println("To run benchmarks:")
	fmt.Println("  go test -bench=.")
}
