package main

import (
	"fmt"
	"strconv"
)

// ModThreeState represents states in the modulo three FSM
type ModThreeState string

const (
	ModS0 ModThreeState = "S0" // Remainder 0
	ModS1 ModThreeState = "S1" // Remainder 1
	ModS2 ModThreeState = "S2" // Remainder 2
)

// BinarySymbol represents binary input symbols
type BinarySymbol rune

const (
	Zero BinarySymbol = '0'
	One  BinarySymbol = '1'
)

// ModThreeAutomaton creates a finite automaton for modulo three calculation
func ModThreeAutomaton() (*FiniteAutomaton, error) {
	// Q = (S0, S1, S2)
	states := []StateID{ModS0, ModS1, ModS2}
	
	// Σ = (0, 1)
	alphabet := []Symbol{Zero, One}
	
	// q0 = S0
	initialState := StateID(ModS0)
	
	// F = (S0, S1, S2) - all states are final states
	finalStates := []StateID{ModS0, ModS1, ModS2}
	
	// δ: transition function
	// δ(S0,0) = S0; δ(S0,1) = S1; δ(S1,0) = S2; δ(S1,1) = S0; δ(S2,0) = S1; δ(S2,1) = S2
	transitionFunc := func(state StateID, symbol Symbol) StateID {
		currentState := state.(ModThreeState)
		inputSymbol := symbol.(BinarySymbol)
		
		switch currentState {
		case ModS0:
			if inputSymbol == Zero {
				return ModS0
			} else { // inputSymbol == One
				return ModS1
			}
		case ModS1:
			if inputSymbol == Zero {
				return ModS2
			} else { // inputSymbol == One
				return ModS0
			}
		case ModS2:
			if inputSymbol == Zero {
				return ModS1
			} else { // inputSymbol == One
				return ModS2
			}
		default:
			return ModS0 // Should never reach here
		}
	}
	
	return NewFiniteAutomaton(states, alphabet, initialState, finalStates, transitionFunc)
}

// ModThreeAdvanced implements modulo three using the advanced FSM library
func ModThreeAdvanced(input string) (int, error) {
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
	
	// Create the modulo three automaton
	fa, err := ModThreeAutomaton()
	if err != nil {
		return 0, fmt.Errorf("failed to create automaton: %v", err)
	}
	
	// Convert string input to symbol sequence
	symbols := make([]Symbol, len(input))
	for i, char := range input {
		symbols[i] = BinarySymbol(char)
	}
	
	// Process the input
	finalState, err := fa.Process(symbols)
	if err != nil {
		return 0, fmt.Errorf("failed to process input: %v", err)
	}
	
	// Convert final state to remainder
	switch finalState.(ModThreeState) {
	case ModS0:
		return 0, nil
	case ModS1:
		return 1, nil
	case ModS2:
		return 2, nil
	default:
		return 0, fmt.Errorf("unexpected final state: %v", finalState)
	}
}

// ModThreeAdvancedWithTrace implements modulo three with detailed tracing
func ModThreeAdvancedWithTrace(input string) (int, error) {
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
	
	// Create the modulo three automaton
	fa, err := ModThreeAutomaton()
	if err != nil {
		return 0, fmt.Errorf("failed to create automaton: %v", err)
	}
	
	fmt.Printf("Finite Automaton Configuration:\n")
	fmt.Printf("Q (States): %v\n", fa.GetStates())
	fmt.Printf("Σ (Alphabet): %v\n", fa.GetAlphabet())
	fmt.Printf("q0 (Initial State): %v\n", fa.InitialState)
	fmt.Printf("F (Final States): %v\n", fa.GetFinalStates())
	fmt.Println()
	
	// Convert string input to symbol sequence
	symbols := make([]Symbol, len(input))
	for i, char := range input {
		symbols[i] = BinarySymbol(char)
	}
	
	// Process the input with tracing
	finalState, err := fa.ProcessWithTrace(symbols)
	if err != nil {
		return 0, fmt.Errorf("failed to process input: %v", err)
	}
	
	// Convert final state to remainder
	var result int
	switch finalState.(ModThreeState) {
	case ModS0:
		result = 0
	case ModS1:
		result = 1
	case ModS2:
		result = 2
	default:
		return 0, fmt.Errorf("unexpected final state: %v", finalState)
	}
	
	fmt.Printf("Output: %d\n", result)
	return result, nil
}

// VerifyModThree verifies the FSM result against standard modulo operation
func VerifyModThree(input string) error {
	// Convert binary string to decimal
	decimal, err := strconv.ParseInt(input, 2, 64)
	if err != nil {
		return fmt.Errorf("failed to parse binary string: %v", err)
	}
	
	// Calculate expected result using standard modulo
	expected := int(decimal % 3)
	
	// Calculate result using FSM
	fsmResult, err := ModThreeAdvanced(input)
	if err != nil {
		return fmt.Errorf("FSM calculation failed: %v", err)
	}
	
	// Compare results
	if fsmResult != expected {
		return fmt.Errorf("mismatch: FSM result %d, expected %d for input %s (decimal %d)", 
			fsmResult, expected, input, decimal)
	}
	
	fmt.Printf("✓ Verified: %s (decimal %d) mod 3 = %d\n", input, decimal, fsmResult)
	return nil
}

// DemoAdvanced demonstrates the advanced FSM implementation
func DemoAdvanced() {
	fmt.Println("=== Advanced Modulo Three FSM ===")
	fmt.Println()
	
	// Test cases
	testCases := []string{
		"1101", // thirteen
		"1110", // fourteen
		"1111", // fifteen
		"110",  // example 1
		"1010", // example 2
		"0",    // zero
		"1",    // one
		"10",   // two
		"11",   // three
		"100",  // four
		"101",  // five
	}
	
	fmt.Println("Testing all cases:")
	for _, input := range testCases {
		err := VerifyModThree(input)
		if err != nil {
			fmt.Printf("✗ Error: %v\n", err)
		}
	}
	
	fmt.Println()
	fmt.Println("=== Detailed Trace Examples ===")
	fmt.Println()
	
	// Show detailed traces for the examples from the description
	fmt.Println("Example 1: \"110\"")
	ModThreeAdvancedWithTrace("110")
	
	fmt.Println()
	fmt.Println("Example 2: \"1010\"")
	ModThreeAdvancedWithTrace("1010")
}
