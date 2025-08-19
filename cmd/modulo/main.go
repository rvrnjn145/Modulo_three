// Package main provides a command-line interface for the modulo three calculator.
//
// This application demonstrates both the standard and advanced implementations
// of the modulo three finite state machine, allowing users to test binary
// strings and see detailed execution traces.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"modulo-three/pkg/modulo"
)

// main is the entry point for the modulo three calculator application.
func main() {
	if len(os.Args) > 1 {
		// Process command line arguments
		processCommandLineInputs(os.Args[1:])
		return
	}

	// Run comprehensive demonstration
	runComprehensiveDemo()
}

// processCommandLineInputs processes binary strings provided as command line arguments.
func processCommandLineInputs(inputs []string) {
	standardCalc := modulo.NewStandardModuloCalculator()
	advancedCalc, err := modulo.NewAdvancedModuloCalculator()
	if err != nil {
		fmt.Printf("Error creating advanced calculator: %v\n", err)
		os.Exit(1)
	}

	for _, input := range inputs {
		fmt.Printf("\n=== Processing input: %s ===\n", input)

		// Standard implementation
		fmt.Printf("\n--- %s ---\n", standardCalc.Name())
		result, err := standardCalc.Calculate(input)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Result: %d\n", result)
		}

		// Advanced implementation
		fmt.Printf("\n--- %s ---\n", advancedCalc.Name())
		result, err = advancedCalc.Calculate(input)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Result: %d\n", result)
		}

		// Verification
		if err := advancedCalc.VerifyAgainstBuiltinModulo(input); err != nil {
			fmt.Printf("Verification failed: %v\n", err)
		} else {
			decimal, _ := strconv.ParseInt(input, 2, 64)
			fmt.Printf("✓ Verified: %s (decimal %d) mod 3 = %d\n", input, decimal, result)
		}
	}
}

// runComprehensiveDemo runs a comprehensive demonstration of both implementations.
func runComprehensiveDemo() {
	fmt.Println("=== Modulo Three Exercise - Go Implementation ===")
	fmt.Println("Demonstrating both Standard and Advanced FSM implementations")
	fmt.Println()

	// Create calculators
	standardCalc := modulo.NewStandardModuloCalculator()
	advancedCalc, err := modulo.NewAdvancedModuloCalculator()
	if err != nil {
		fmt.Printf("Error creating advanced calculator: %v\n", err)
		os.Exit(1)
	}

	// Run basic functionality demo
	runBasicFunctionalityDemo(standardCalc, advancedCalc)

	fmt.Println()
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println()

	// Run detailed trace examples
	runDetailedTraceExamples(standardCalc, advancedCalc)

	fmt.Println()
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println()

	// Run verification demo
	runVerificationDemo(advancedCalc)

	// Show usage information
	showUsageInformation()
}

// runBasicFunctionalityDemo demonstrates basic functionality of both implementations.
func runBasicFunctionalityDemo(standardCalc modulo.ModuloCalculator, advancedCalc modulo.ModuloCalculator) {
	fmt.Printf("=== Basic Functionality Demo ===\n")
	fmt.Printf("Testing both %s and %s\n", standardCalc.Name(), advancedCalc.Name())
	fmt.Println()

	testCases := []struct {
		input    string
		expected int
		name     string
	}{
		{"1101", 1, "thirteen"},
		{"1110", 2, "fourteen"},
		{"1111", 0, "fifteen"},
		{"110", 0, "example_1"},
		{"1010", 1, "example_2"},
		{"0", 0, "zero"},
		{"1", 1, "one"},
		{"10", 2, "two"},
		{"11", 0, "three"},
	}

	for _, tc := range testCases {
		// Test standard implementation
		standardResult, err := standardCalc.Calculate(tc.input)
		if err != nil {
			fmt.Printf("✗ Standard %s: Error - %v\n", tc.name, err)
			continue
		}

		// Test advanced implementation
		advancedResult, err := advancedCalc.Calculate(tc.input)
		if err != nil {
			fmt.Printf("✗ Advanced %s: Error - %v\n", tc.name, err)
			continue
		}

		// Verify results match
		status := "✓"
		if standardResult != tc.expected || advancedResult != tc.expected || standardResult != advancedResult {
			status = "✗"
		}

		fmt.Printf("%s %s (\"%s\"): Standard=%d, Advanced=%d, Expected=%d\n",
			status, tc.name, tc.input, standardResult, advancedResult, tc.expected)
	}
}

// runDetailedTraceExamples shows detailed execution traces for educational purposes.
func runDetailedTraceExamples(standardCalc modulo.ModuloCalculator, advancedCalc modulo.ModuloCalculator) {
	fmt.Println("=== Detailed Execution Traces ===")
	fmt.Println("Showing step-by-step FSM execution for educational purposes")
	fmt.Println()

	examples := []string{"110", "1010", "1101"}

	for _, example := range examples {
		fmt.Printf("--- Tracing execution for \"%s\" ---\n", example)

		fmt.Printf("\n%s:\n", standardCalc.Name())
		result, err := standardCalc.CalculateWithTrace(example)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Final result: %d\n", result)
		}

		fmt.Printf("\n%s:\n", advancedCalc.Name())
		result, err = advancedCalc.CalculateWithTrace(example)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			fmt.Printf("Final result: %d\n", result)
		}

		fmt.Println()
	}
}

// runVerificationDemo demonstrates verification against built-in modulo operation.
func runVerificationDemo(advancedCalc *modulo.AdvancedModuloCalculator) {
	fmt.Println("=== Verification Against Built-in Modulo ===")
	fmt.Println("Verifying FSM results match Go's built-in modulo operator")
	fmt.Println()

	testCases := []string{
		"1101", "1110", "1111", "110", "1010",
		"100000000", "101010101", "111111111",
		"1000000001", "1111111111111111",
	}

	successCount := 0
	for _, input := range testCases {
		err := advancedCalc.VerifyAgainstBuiltinModulo(input)
		if err != nil {
			fmt.Printf("✗ Verification failed for %s: %v\n", input, err)
		} else {
			decimal, _ := strconv.ParseInt(input, 2, 64)
			result, _ := advancedCalc.Calculate(input)
			fmt.Printf("✓ Verified: %s (decimal %d) mod 3 = %d\n", input, decimal, result)
			successCount++
		}
	}

	fmt.Printf("\nVerification Summary: %d/%d tests passed\n", successCount, len(testCases))
}

// showUsageInformation displays usage instructions for the application.
func showUsageInformation() {
	fmt.Println("=== Usage Information ===")
	fmt.Println()
	fmt.Println("Command Line Usage:")
	fmt.Println("  go run cmd/modulo/main.go                    # Run comprehensive demo")
	fmt.Println("  go run cmd/modulo/main.go <binary_string>... # Test specific inputs")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  go run cmd/modulo/main.go 1101 1110 1111")
	fmt.Println("  go run cmd/modulo/main.go 110 1010")
	fmt.Println()
	fmt.Println("Testing:")
	fmt.Println("  go test ./...                                # Run all tests")
	fmt.Println("  go test -v ./pkg/modulo                     # Run modulo package tests")
	fmt.Println("  go test -cover ./...                        # Run tests with coverage")
	fmt.Println("  go test -bench=. ./...                      # Run benchmarks")
	fmt.Println()
	fmt.Println("Build:")
	fmt.Println("  go build -o modulo cmd/modulo/main.go       # Build executable")
	fmt.Println("  ./modulo 1101 1110 1111                     # Run built executable")
}
