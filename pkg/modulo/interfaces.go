// Package modulo provides finite state machine implementations for modulo arithmetic operations.
//
// This package implements both a direct FSM approach and a generic automaton-based approach
// for computing modulo three operations on binary strings. The implementations follow
// formal automata theory principles and provide comprehensive error handling and validation.
package modulo

import "fmt"

// ModuloCalculator defines the interface for modulo three calculations.
// This interface allows for different implementation strategies while maintaining
// a consistent API for clients.
type ModuloCalculator interface {
	// Calculate computes the remainder when the binary string is divided by 3.
	// Returns an error if the input is invalid (empty, non-binary characters).
	Calculate(binaryString string) (int, error)
	
	// CalculateWithTrace performs the same calculation but provides detailed
	// execution tracing for debugging and educational purposes.
	CalculateWithTrace(binaryString string) (int, error)
	
	// Name returns a human-readable name for this calculator implementation.
	Name() string
}

// InputValidator defines the interface for validating binary string inputs.
type InputValidator interface {
	// Validate checks if the input string is a valid binary representation.
	// Returns an error describing the validation failure, or nil if valid.
	Validate(input string) error
}

// StateTracer defines the interface for tracing state machine execution.
type StateTracer interface {
	// TraceStep records a single step in the state machine execution.
	TraceStep(step int, currentState, input, nextState string)
	
	// TraceInitial records the initial state of the machine.
	TraceInitial(initialState string)
	
	// TraceFinal records the final state and result.
	TraceFinal(finalState string, result int)
	
	// Reset clears any previous trace information.
	Reset()
}

// BinaryStringValidator provides validation for binary string inputs.
type BinaryStringValidator struct{}

// Validate implements InputValidator.Validate.
func (v *BinaryStringValidator) Validate(input string) error {
	if input == "" {
		return fmt.Errorf("input cannot be empty")
	}
	
	for i, char := range input {
		if char != '0' && char != '1' {
			return fmt.Errorf("invalid character '%c' at position %d: input must contain only '0' and '1'", char, i)
		}
	}
	
	return nil
}

// ConsoleTracer provides console-based tracing of state machine execution.
type ConsoleTracer struct {
	enabled bool
}

// NewConsoleTracer creates a new console tracer.
func NewConsoleTracer(enabled bool) *ConsoleTracer {
	return &ConsoleTracer{enabled: enabled}
}

// TraceStep implements StateTracer.TraceStep.
func (t *ConsoleTracer) TraceStep(step int, currentState, input, nextState string) {
	if t.enabled {
		fmt.Printf("Step %d: Current state = %s, Input = %s, Next state = %s\n",
			step, currentState, input, nextState)
	}
}

// TraceInitial implements StateTracer.TraceInitial.
func (t *ConsoleTracer) TraceInitial(initialState string) {
	if t.enabled {
		fmt.Printf("Initial state: %s\n", initialState)
	}
}

// TraceFinal implements StateTracer.TraceFinal.
func (t *ConsoleTracer) TraceFinal(finalState string, result int) {
	if t.enabled {
		fmt.Printf("Final state: %s, Output: %d\n", finalState, result)
	}
}

// Reset implements StateTracer.Reset.
func (t *ConsoleTracer) Reset() {
	// Console tracer doesn't need to reset anything
}

// SetEnabled controls whether tracing output is produced.
func (t *ConsoleTracer) SetEnabled(enabled bool) {
	t.enabled = enabled
}
