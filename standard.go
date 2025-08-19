package main

import (
	"fmt"
)

// State represents the FSM states for modulo three calculation
type State int

const (
	S0 State = iota // Remainder 0
	S1              // Remainder 1
	S2              // Remainder 2
)

// String returns the string representation of the state
func (s State) String() string {
	switch s {
	case S0:
		return "S0"
	case S1:
		return "S1"
	case S2:
		return "S2"
	default:
		return "Unknown"
	}
}

// ModThree implements the standard modulo three FSM algorithm
// Takes a binary string and returns the remainder when divided by 3
func ModThree(input string) (int, error) {
	// Validate input
	if input == "" {
		return 0, fmt.Errorf("input cannot be empty")
	}

	// Check if input contains only 0s and 1s
	for _, char := range input {
		if char != '0' && char != '1' {
			return 0, fmt.Errorf("input must contain only '0' and '1' characters")
		}
	}

	// Initialize FSM
	currentState := S0

	// Process each bit from most significant to least significant
	for _, bit := range input {
		currentState = transition(currentState, bit)
	}

	// Return the remainder based on final state
	return int(currentState), nil
}

// transition implements the state transition function
// Based on the FSM diagram:
// δ(S0,0) = S0; δ(S0,1) = S1; δ(S1,0) = S2; δ(S1,1) = S0; δ(S2,0) = S1; δ(S2,1) = S2
func transition(currentState State, input rune) State {
	switch currentState {
	case S0:
		if input == '0' {
			return S0
		} else { // input == '1'
			return S1
		}
	case S1:
		if input == '0' {
			return S2
		} else { // input == '1'
			return S0
		}
	case S2:
		if input == '0' {
			return S1
		} else { // input == '1'
			return S2
		}
	default:
		return S0 // Should never reach here with valid input
	}
}

// ModThreeWithTrace provides detailed tracing of the FSM execution
func ModThreeWithTrace(input string) (int, error) {
	// Validate input
	if input == "" {
		return 0, fmt.Errorf("input cannot be empty")
	}

	// Check if input contains only 0s and 1s
	for _, char := range input {
		if char != '0' && char != '1' {
			return 0, fmt.Errorf("input must contain only '0' and '1' characters")
		}
	}

	fmt.Printf("Processing binary string: %s\n", input)
	fmt.Printf("Initial state: %s\n", S0)

	currentState := S0

	// Process each bit with detailed logging
	for i, bit := range input {
		nextState := transition(currentState, bit)
		fmt.Printf("Step %d: Current state = %s, Input = %c, Next state = %s\n",
			i+1, currentState, bit, nextState)
		currentState = nextState
	}

	result := int(currentState)
	fmt.Printf("Final state: %s, Output: %d\n", currentState, result)

	return result, nil
}

// runStandardDemo demonstrates the standard implementation
func runStandardDemo() {
	// Test cases from the description
	testCases := []struct {
		input    string
		expected int
	}{
		{"1101", 1}, // thirteen
		{"1110", 2}, // fourteen
		{"1111", 0}, // fifteen
		{"110", 0},  // example 1
		{"1010", 1}, // example 2
		{"0", 0},    // zero
		{"1", 1},    // one
		{"10", 2},   // two
		{"11", 0},   // three
	}

	fmt.Println("=== Standard Modulo Three FSM ===")
	fmt.Println()

	for _, tc := range testCases {
		result, err := ModThree(tc.input)
		if err != nil {
			fmt.Printf("Error processing %s: %v\n", tc.input, err)
			continue
		}

		status := "✓"
		if result != tc.expected {
			status = "✗"
		}

		fmt.Printf("%s ModThree(\"%s\") = %d (expected %d)\n",
			status, tc.input, result, tc.expected)
	}

	fmt.Println()
	fmt.Println("=== Detailed Trace Examples ===")
	fmt.Println()

	// Show detailed traces for the examples from the description
	fmt.Println("Example 1: \"110\"")
	ModThreeWithTrace("110")

	fmt.Println()
	fmt.Println("Example 2: \"1010\"")
	ModThreeWithTrace("1010")
}
