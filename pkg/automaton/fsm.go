// Package automaton provides a generic finite state machine implementation
// following formal automata theory principles.
//
// This package implements the mathematical definition of a finite automaton
// as a 5-tuple (Q,Σ,q₀,F,δ) and provides a flexible framework for creating
// various types of finite state machines.
package automaton

import (
	"fmt"
	"strings"
)

// Symbol represents an input symbol in the alphabet Σ.
type Symbol interface{}

// StateID represents a state identifier in the set of states Q.
type StateID interface{}

// TransitionFunction defines the transition function δ:Q×Σ→Q.
// It takes a current state and input symbol and returns the next state.
type TransitionFunction func(state StateID, symbol Symbol) StateID

// FiniteAutomaton represents a finite automaton as a 5-tuple (Q,Σ,q₀,F,δ).
// This implementation follows formal automata theory and provides comprehensive
// validation and error handling.
type FiniteAutomaton struct {
	// states represents Q: finite set of states
	states map[StateID]bool
	
	// alphabet represents Σ: finite input alphabet
	alphabet map[Symbol]bool
	
	// initialState represents q₀: initial state (q₀ ∈ Q)
	initialState StateID
	
	// finalStates represents F: set of accepting/final states (F ⊆ Q)
	finalStates map[StateID]bool
	
	// transitionFunc represents δ: transition function
	transitionFunc TransitionFunction
	
	// name provides a human-readable identifier for this automaton
	name string
}

// AutomatonConfig holds the configuration for creating a finite automaton.
type AutomatonConfig struct {
	States         []StateID
	Alphabet       []Symbol
	InitialState   StateID
	FinalStates    []StateID
	TransitionFunc TransitionFunction
	Name           string
}

// NewFiniteAutomaton creates a new finite automaton with comprehensive validation.
func NewFiniteAutomaton(config AutomatonConfig) (*FiniteAutomaton, error) {
	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("invalid automaton configuration: %w", err)
	}
	
	// Create state set
	stateSet := make(map[StateID]bool, len(config.States))
	for _, state := range config.States {
		stateSet[state] = true
	}
	
	// Create alphabet set
	alphabetSet := make(map[Symbol]bool, len(config.Alphabet))
	for _, symbol := range config.Alphabet {
		alphabetSet[symbol] = true
	}
	
	// Create final states set
	finalStateSet := make(map[StateID]bool, len(config.FinalStates))
	for _, state := range config.FinalStates {
		finalStateSet[state] = true
	}
	
	return &FiniteAutomaton{
		states:         stateSet,
		alphabet:       alphabetSet,
		initialState:   config.InitialState,
		finalStates:    finalStateSet,
		transitionFunc: config.TransitionFunc,
		name:           config.Name,
	}, nil
}

// validateConfig performs comprehensive validation of the automaton configuration.
func validateConfig(config AutomatonConfig) error {
	if len(config.States) == 0 {
		return fmt.Errorf("states cannot be empty")
	}
	
	if len(config.Alphabet) == 0 {
		return fmt.Errorf("alphabet cannot be empty")
	}
	
	if config.TransitionFunc == nil {
		return fmt.Errorf("transition function cannot be nil")
	}
	
	// Validate that initial state is in the set of states
	stateSet := make(map[StateID]bool)
	for _, state := range config.States {
		if state == nil {
			return fmt.Errorf("state cannot be nil")
		}
		stateSet[state] = true
	}
	
	if !stateSet[config.InitialState] {
		return fmt.Errorf("initial state %v is not in the set of states", config.InitialState)
	}
	
	// Validate that all final states are in the set of states
	for _, state := range config.FinalStates {
		if !stateSet[state] {
			return fmt.Errorf("final state %v is not in the set of states", state)
		}
	}
	
	// Validate alphabet symbols
	for _, symbol := range config.Alphabet {
		if symbol == nil {
			return fmt.Errorf("alphabet symbol cannot be nil")
		}
	}
	
	return nil
}

// Process processes an input sequence and returns the final state.
func (fa *FiniteAutomaton) Process(input []Symbol) (StateID, error) {
	if len(input) == 0 {
		return fa.initialState, nil
	}
	
	currentState := fa.initialState
	
	for i, symbol := range input {
		if err := fa.validateSymbol(symbol); err != nil {
			return nil, fmt.Errorf("invalid symbol at position %d: %w", i, err)
		}
		
		nextState := fa.transitionFunc(currentState, symbol)
		
		if err := fa.validateState(nextState); err != nil {
			return nil, fmt.Errorf("transition function returned invalid state at position %d: %w", i, err)
		}
		
		currentState = nextState
	}
	
	return currentState, nil
}

// ProcessWithTrace processes input with detailed tracing information.
func (fa *FiniteAutomaton) ProcessWithTrace(input []Symbol) (StateID, []TraceStep, error) {
	var trace []TraceStep
	
	if len(input) == 0 {
		return fa.initialState, trace, nil
	}
	
	currentState := fa.initialState
	trace = append(trace, TraceStep{
		Step:         0,
		CurrentState: currentState,
		Input:        nil,
		NextState:    currentState,
		Description:  "Initial state",
	})
	
	for i, symbol := range input {
		if err := fa.validateSymbol(symbol); err != nil {
			return nil, trace, fmt.Errorf("invalid symbol at position %d: %w", i, err)
		}
		
		nextState := fa.transitionFunc(currentState, symbol)
		
		if err := fa.validateState(nextState); err != nil {
			return nil, trace, fmt.Errorf("transition function returned invalid state at position %d: %w", i, err)
		}
		
		trace = append(trace, TraceStep{
			Step:         i + 1,
			CurrentState: currentState,
			Input:        symbol,
			NextState:    nextState,
			Description:  fmt.Sprintf("Process symbol %v", symbol),
		})
		
		currentState = nextState
	}
	
	return currentState, trace, nil
}

// TraceStep represents a single step in the automaton execution trace.
type TraceStep struct {
	Step         int
	CurrentState StateID
	Input        Symbol
	NextState    StateID
	Description  string
}

// String returns a string representation of the trace step.
func (ts TraceStep) String() string {
	if ts.Input == nil {
		return fmt.Sprintf("Step %d: %s (%s)", ts.Step, ts.CurrentState, ts.Description)
	}
	return fmt.Sprintf("Step %d: %s --(%v)--> %s", ts.Step, ts.CurrentState, ts.Input, ts.NextState)
}

// validateSymbol checks if a symbol is in the alphabet.
func (fa *FiniteAutomaton) validateSymbol(symbol Symbol) error {
	if !fa.alphabet[symbol] {
		return fmt.Errorf("symbol %v is not in the alphabet", symbol)
	}
	return nil
}

// validateState checks if a state is in the set of states.
func (fa *FiniteAutomaton) validateState(state StateID) error {
	if !fa.states[state] {
		return fmt.Errorf("state %v is not in the set of states", state)
	}
	return nil
}

// IsAccepting checks if a state is an accepting/final state.
func (fa *FiniteAutomaton) IsAccepting(state StateID) bool {
	return fa.finalStates[state]
}

// Accept checks if the automaton accepts the given input sequence.
func (fa *FiniteAutomaton) Accept(input []Symbol) (bool, error) {
	finalState, err := fa.Process(input)
	if err != nil {
		return false, err
	}
	
	return fa.IsAccepting(finalState), nil
}

// GetStates returns all states in the automaton.
func (fa *FiniteAutomaton) GetStates() []StateID {
	states := make([]StateID, 0, len(fa.states))
	for state := range fa.states {
		states = append(states, state)
	}
	return states
}

// GetAlphabet returns the alphabet of the automaton.
func (fa *FiniteAutomaton) GetAlphabet() []Symbol {
	alphabet := make([]Symbol, 0, len(fa.alphabet))
	for symbol := range fa.alphabet {
		alphabet = append(alphabet, symbol)
	}
	return alphabet
}

// GetFinalStates returns all final states.
func (fa *FiniteAutomaton) GetFinalStates() []StateID {
	finalStates := make([]StateID, 0, len(fa.finalStates))
	for state := range fa.finalStates {
		finalStates = append(finalStates, state)
	}
	return finalStates
}

// GetInitialState returns the initial state.
func (fa *FiniteAutomaton) GetInitialState() StateID {
	return fa.initialState
}

// GetName returns the name of the automaton.
func (fa *FiniteAutomaton) GetName() string {
	return fa.name
}

// String returns a string representation of the automaton.
func (fa *FiniteAutomaton) String() string {
	var parts []string
	parts = append(parts, fmt.Sprintf("Name: %s", fa.name))
	parts = append(parts, fmt.Sprintf("Q (States): %v", fa.GetStates()))
	parts = append(parts, fmt.Sprintf("Σ (Alphabet): %v", fa.GetAlphabet()))
	parts = append(parts, fmt.Sprintf("q₀ (Initial): %v", fa.initialState))
	parts = append(parts, fmt.Sprintf("F (Final): %v", fa.GetFinalStates()))
	
	return fmt.Sprintf("FiniteAutomaton{\n  %s\n}", strings.Join(parts, ",\n  "))
}
