package modulo

import (
	"fmt"
	"strconv"

	"modulo-three/pkg/automaton"
)

// ModThreeState represents states in the modulo three FSM.
type ModThreeState string

const (
	// ModS0 represents remainder 0 (divisible by 3)
	ModS0 ModThreeState = "S0"
	// ModS1 represents remainder 1
	ModS1 ModThreeState = "S1"
	// ModS2 represents remainder 2
	ModS2 ModThreeState = "S2"
)

// ToRemainder converts the state to its corresponding remainder value.
func (s ModThreeState) ToRemainder() int {
	switch s {
	case ModS0:
		return 0
	case ModS1:
		return 1
	case ModS2:
		return 2
	default:
		return 0 // Should never happen
	}
}

// BinarySymbol represents binary input symbols.
type BinarySymbol rune

const (
	// Zero represents the binary digit '0'
	Zero BinarySymbol = '0'
	// One represents the binary digit '1'
	One BinarySymbol = '1'
)

// AdvancedModuloCalculator implements ModuloCalculator using a generic FSM approach.
// This implementation demonstrates the use of formal automata theory and provides
// a flexible framework that can be extended to other modulo operations.
type AdvancedModuloCalculator struct {
	automaton *automaton.FiniteAutomaton
	validator InputValidator
	tracer    StateTracer
}

// NewAdvancedModuloCalculator creates a new advanced modulo calculator.
func NewAdvancedModuloCalculator() (*AdvancedModuloCalculator, error) {
	fa, err := createModThreeAutomaton()
	if err != nil {
		return nil, fmt.Errorf("failed to create automaton: %w", err)
	}

	return &AdvancedModuloCalculator{
		automaton: fa,
		validator: &BinaryStringValidator{},
		tracer:    NewConsoleTracer(false),
	}, nil
}

// NewAdvancedModuloCalculatorWithTracer creates a new advanced calculator with custom tracer.
func NewAdvancedModuloCalculatorWithTracer(tracer StateTracer) (*AdvancedModuloCalculator, error) {
	fa, err := createModThreeAutomaton()
	if err != nil {
		return nil, fmt.Errorf("failed to create automaton: %w", err)
	}

	return &AdvancedModuloCalculator{
		automaton: fa,
		validator: &BinaryStringValidator{},
		tracer:    tracer,
	}, nil
}

// createModThreeAutomaton creates the finite automaton for modulo three calculation.
// Configuration based on formal definition:
// Q = {S0, S1, S2}
// Σ = {0, 1}
// q₀ = S0
// F = {S0, S1, S2} (all states are final)
// δ = transition function as per the state diagram
func createModThreeAutomaton() (*automaton.FiniteAutomaton, error) {
	config := automaton.AutomatonConfig{
		States:       []automaton.StateID{ModS0, ModS1, ModS2},
		Alphabet:     []automaton.Symbol{Zero, One},
		InitialState: automaton.StateID(ModS0),
		FinalStates:  []automaton.StateID{ModS0, ModS1, ModS2},
		TransitionFunc: func(state automaton.StateID, symbol automaton.Symbol) automaton.StateID {
			currentState := state.(ModThreeState)
			inputSymbol := symbol.(BinarySymbol)

			// Implement transition rules:
			// δ(S0,0) = S0; δ(S0,1) = S1
			// δ(S1,0) = S2; δ(S1,1) = S0
			// δ(S2,0) = S1; δ(S2,1) = S2
			switch currentState {
			case ModS0:
				if inputSymbol == Zero {
					return ModS0
				}
				return ModS1 // inputSymbol == One
			case ModS1:
				if inputSymbol == Zero {
					return ModS2
				}
				return ModS0 // inputSymbol == One
			case ModS2:
				if inputSymbol == Zero {
					return ModS1
				}
				return ModS2 // inputSymbol == One
			default:
				return ModS0 // Should never reach here
			}
		},
		Name: "Modulo Three Finite Automaton",
	}

	return automaton.NewFiniteAutomaton(config)
}

// Name implements ModuloCalculator.Name.
func (c *AdvancedModuloCalculator) Name() string {
	return "Advanced FSM Implementation (Generic Automaton)"
}

// Calculate implements ModuloCalculator.Calculate.
func (c *AdvancedModuloCalculator) Calculate(binaryString string) (int, error) {
	if err := c.validator.Validate(binaryString); err != nil {
		return 0, fmt.Errorf("validation failed: %w", err)
	}

	symbols, err := c.stringToSymbols(binaryString)
	if err != nil {
		return 0, fmt.Errorf("failed to convert input: %w", err)
	}

	finalState, err := c.automaton.Process(symbols)
	if err != nil {
		return 0, fmt.Errorf("automaton processing failed: %w", err)
	}

	return c.stateToRemainder(finalState)
}

// CalculateWithTrace implements ModuloCalculator.CalculateWithTrace.
func (c *AdvancedModuloCalculator) CalculateWithTrace(binaryString string) (int, error) {
	if err := c.validator.Validate(binaryString); err != nil {
		return 0, fmt.Errorf("validation failed: %w", err)
	}

	c.tracer.Reset()
	c.tracer.TraceInitial(string(ModS0))

	symbols, err := c.stringToSymbols(binaryString)
	if err != nil {
		return 0, fmt.Errorf("failed to convert input: %w", err)
	}

	finalState, trace, err := c.automaton.ProcessWithTrace(symbols)
	if err != nil {
		return 0, fmt.Errorf("automaton processing failed: %w", err)
	}

	// Convert automaton trace to our tracer format
	for _, step := range trace[1:] { // Skip initial state as we already traced it
		c.tracer.TraceStep(
			step.Step,
			fmt.Sprintf("%v", step.CurrentState),
			fmt.Sprintf("%c", step.Input.(BinarySymbol)),
			fmt.Sprintf("%v", step.NextState),
		)
	}

	result, err := c.stateToRemainder(finalState)
	if err != nil {
		return 0, err
	}

	c.tracer.TraceFinal(fmt.Sprintf("%v", finalState), result)
	return result, nil
}

// stringToSymbols converts a binary string to a slice of symbols.
func (c *AdvancedModuloCalculator) stringToSymbols(binaryString string) ([]automaton.Symbol, error) {
	symbols := make([]automaton.Symbol, len(binaryString))
	for i, char := range binaryString {
		symbols[i] = BinarySymbol(char)
	}
	return symbols, nil
}

// stateToRemainder converts a state to its remainder value.
func (c *AdvancedModuloCalculator) stateToRemainder(state automaton.StateID) (int, error) {
	modState, ok := state.(ModThreeState)
	if !ok {
		return 0, fmt.Errorf("unexpected state type: %T", state)
	}
	return modState.ToRemainder(), nil
}

// GetAutomaton returns the underlying finite automaton for inspection.
func (c *AdvancedModuloCalculator) GetAutomaton() *automaton.FiniteAutomaton {
	return c.automaton
}

// SetTracer allows changing the tracer implementation.
func (c *AdvancedModuloCalculator) SetTracer(tracer StateTracer) {
	c.tracer = tracer
}

// SetValidator allows changing the validator implementation.
func (c *AdvancedModuloCalculator) SetValidator(validator InputValidator) {
	c.validator = validator
}

// VerifyAgainstBuiltinModulo verifies the FSM result against standard modulo operation.
func (c *AdvancedModuloCalculator) VerifyAgainstBuiltinModulo(binaryString string) error {
	// Convert binary string to decimal
	decimal, err := strconv.ParseInt(binaryString, 2, 64)
	if err != nil {
		return fmt.Errorf("failed to parse binary string: %w", err)
	}

	// Calculate expected result using standard modulo
	expected := int(decimal % 3)

	// Calculate result using FSM
	fsmResult, err := c.Calculate(binaryString)
	if err != nil {
		return fmt.Errorf("FSM calculation failed: %w", err)
	}

	// Compare results
	if fsmResult != expected {
		return fmt.Errorf("mismatch: FSM result %d, expected %d for input %s (decimal %d)",
			fsmResult, expected, binaryString, decimal)
	}

	return nil
}
