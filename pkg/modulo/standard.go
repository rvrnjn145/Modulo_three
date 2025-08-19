package modulo

import (
	"fmt"
)

// State represents the FSM states for modulo three calculation.
// Each state corresponds to a remainder value when dividing by 3.
type State int

const (
	// S0 represents remainder 0 (divisible by 3)
	S0 State = iota
	// S1 represents remainder 1
	S1
	// S2 represents remainder 2
	S2
)

// String returns the string representation of the state.
func (s State) String() string {
	switch s {
	case S0:
		return "S0"
	case S1:
		return "S1"
	case S2:
		return "S2"
	default:
		return fmt.Sprintf("Unknown(%d)", int(s))
	}
}

// ToRemainder converts the state to its corresponding remainder value.
func (s State) ToRemainder() int {
	return int(s)
}

// StandardModuloCalculator implements ModuloCalculator using a direct FSM approach.
// This implementation follows the state transition diagram provided in the exercise
// and provides optimal performance for the specific modulo-three use case.
type StandardModuloCalculator struct {
	validator InputValidator
	tracer    StateTracer
}

// NewStandardModuloCalculator creates a new standard modulo calculator.
func NewStandardModuloCalculator() *StandardModuloCalculator {
	return &StandardModuloCalculator{
		validator: &BinaryStringValidator{},
		tracer:    NewConsoleTracer(false),
	}
}

// NewStandardModuloCalculatorWithTracer creates a new standard calculator with custom tracer.
func NewStandardModuloCalculatorWithTracer(tracer StateTracer) *StandardModuloCalculator {
	return &StandardModuloCalculator{
		validator: &BinaryStringValidator{},
		tracer:    tracer,
	}
}

// Name implements ModuloCalculator.Name.
func (c *StandardModuloCalculator) Name() string {
	return "Standard FSM Implementation"
}

// Calculate implements ModuloCalculator.Calculate.
func (c *StandardModuloCalculator) Calculate(binaryString string) (int, error) {
	if err := c.validator.Validate(binaryString); err != nil {
		return 0, fmt.Errorf("validation failed: %w", err)
	}

	currentState := S0

	// Process each bit from most significant to least significant
	for _, bit := range binaryString {
		currentState = c.transition(currentState, bit)
	}

	return currentState.ToRemainder(), nil
}

// CalculateWithTrace implements ModuloCalculator.CalculateWithTrace.
func (c *StandardModuloCalculator) CalculateWithTrace(binaryString string) (int, error) {
	if err := c.validator.Validate(binaryString); err != nil {
		return 0, fmt.Errorf("validation failed: %w", err)
	}

	c.tracer.Reset()
	c.tracer.TraceInitial(S0.String())

	currentState := S0

	// Process each bit with detailed logging
	for i, bit := range binaryString {
		nextState := c.transition(currentState, bit)
		c.tracer.TraceStep(i+1, currentState.String(), string(bit), nextState.String())
		currentState = nextState
	}

	result := currentState.ToRemainder()
	c.tracer.TraceFinal(currentState.String(), result)

	return result, nil
}

// transition implements the state transition function based on the FSM diagram.
// Transition rules:
// δ(S0,0) = S0; δ(S0,1) = S1
// δ(S1,0) = S2; δ(S1,1) = S0
// δ(S2,0) = S1; δ(S2,1) = S2
func (c *StandardModuloCalculator) transition(currentState State, input rune) State {
	switch currentState {
	case S0:
		if input == '0' {
			return S0
		}
		return S1 // input == '1'
	case S1:
		if input == '0' {
			return S2
		}
		return S0 // input == '1'
	case S2:
		if input == '0' {
			return S1
		}
		return S2 // input == '1'
	default:
		// This should never happen with valid input, but we handle it gracefully
		return S0
	}
}

// SetTracer allows changing the tracer implementation.
func (c *StandardModuloCalculator) SetTracer(tracer StateTracer) {
	c.tracer = tracer
}

// SetValidator allows changing the validator implementation.
func (c *StandardModuloCalculator) SetValidator(validator InputValidator) {
	c.validator = validator
}

// GetCurrentTransitionTable returns a human-readable representation of the transition table.
func (c *StandardModuloCalculator) GetCurrentTransitionTable() map[string]map[string]string {
	return map[string]map[string]string{
		"S0": {"0": "S0", "1": "S1"},
		"S1": {"0": "S2", "1": "S0"},
		"S2": {"0": "S1", "1": "S2"},
	}
}
