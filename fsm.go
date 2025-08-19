package main

import (
	"fmt"
)

// Symbol represents an input symbol in the alphabet
type Symbol interface{}

// State represents a state in the finite automaton
type StateID interface{}

// TransitionFunction defines the transition function δ:Q×Σ→Q
type TransitionFunction func(state StateID, symbol Symbol) StateID

// FiniteAutomaton represents a finite automaton (FA) as a 5-tuple (Q,Σ,q0,F,δ)
type FiniteAutomaton struct {
	// Q: finite set of states
	States map[StateID]bool
	
	// Σ: finite input alphabet
	Alphabet map[Symbol]bool
	
	// q0: initial state
	InitialState StateID
	
	// F: set of accepting/final states
	FinalStates map[StateID]bool
	
	// δ: transition function
	TransitionFunc TransitionFunction
}

// NewFiniteAutomaton creates a new finite automaton
func NewFiniteAutomaton(
	states []StateID,
	alphabet []Symbol,
	initialState StateID,
	finalStates []StateID,
	transitionFunc TransitionFunction,
) (*FiniteAutomaton, error) {
	
	// Validate that initial state is in the set of states
	stateSet := make(map[StateID]bool)
	for _, state := range states {
		stateSet[state] = true
	}
	
	if !stateSet[initialState] {
		return nil, fmt.Errorf("initial state %v is not in the set of states", initialState)
	}
	
	// Validate that all final states are in the set of states
	finalStateSet := make(map[StateID]bool)
	for _, state := range finalStates {
		if !stateSet[state] {
			return nil, fmt.Errorf("final state %v is not in the set of states", state)
		}
		finalStateSet[state] = true
	}
	
	// Create alphabet set
	alphabetSet := make(map[Symbol]bool)
	for _, symbol := range alphabet {
		alphabetSet[symbol] = true
	}
	
	return &FiniteAutomaton{
		States:         stateSet,
		Alphabet:       alphabetSet,
		InitialState:   initialState,
		FinalStates:    finalStateSet,
		TransitionFunc: transitionFunc,
	}, nil
}

// Process processes an input sequence and returns the final state
func (fa *FiniteAutomaton) Process(input []Symbol) (StateID, error) {
	currentState := fa.InitialState
	
	for _, symbol := range input {
		// Validate that symbol is in alphabet
		if !fa.Alphabet[symbol] {
			return nil, fmt.Errorf("symbol %v is not in the alphabet", symbol)
		}
		
		// Apply transition function
		nextState := fa.TransitionFunc(currentState, symbol)
		
		// Validate that next state is valid
		if !fa.States[nextState] {
			return nil, fmt.Errorf("transition function returned invalid state %v", nextState)
		}
		
		currentState = nextState
	}
	
	return currentState, nil
}

// ProcessWithTrace processes input with detailed tracing
func (fa *FiniteAutomaton) ProcessWithTrace(input []Symbol) (StateID, error) {
	fmt.Printf("Processing input sequence: %v\n", input)
	fmt.Printf("Initial state: %v\n", fa.InitialState)
	
	currentState := fa.InitialState
	
	for i, symbol := range input {
		// Validate that symbol is in alphabet
		if !fa.Alphabet[symbol] {
			return nil, fmt.Errorf("symbol %v is not in the alphabet", symbol)
		}
		
		// Apply transition function
		nextState := fa.TransitionFunc(currentState, symbol)
		
		// Validate that next state is valid
		if !fa.States[nextState] {
			return nil, fmt.Errorf("transition function returned invalid state %v", nextState)
		}
		
		fmt.Printf("Step %d: Current state = %v, Input = %v, Next state = %v\n", 
			i+1, currentState, symbol, nextState)
		
		currentState = nextState
	}
	
	fmt.Printf("Final state: %v\n", currentState)
	return currentState, nil
}

// IsAccepting checks if a state is an accepting/final state
func (fa *FiniteAutomaton) IsAccepting(state StateID) bool {
	return fa.FinalStates[state]
}

// Accept checks if the automaton accepts the given input sequence
func (fa *FiniteAutomaton) Accept(input []Symbol) (bool, error) {
	finalState, err := fa.Process(input)
	if err != nil {
		return false, err
	}
	
	return fa.IsAccepting(finalState), nil
}

// GetStates returns all states in the automaton
func (fa *FiniteAutomaton) GetStates() []StateID {
	states := make([]StateID, 0, len(fa.States))
	for state := range fa.States {
		states = append(states, state)
	}
	return states
}

// GetAlphabet returns the alphabet of the automaton
func (fa *FiniteAutomaton) GetAlphabet() []Symbol {
	alphabet := make([]Symbol, 0, len(fa.Alphabet))
	for symbol := range fa.Alphabet {
		alphabet = append(alphabet, symbol)
	}
	return alphabet
}

// GetFinalStates returns all final states
func (fa *FiniteAutomaton) GetFinalStates() []StateID {
	finalStates := make([]StateID, 0, len(fa.FinalStates))
	for state := range fa.FinalStates {
		finalStates = append(finalStates, state)
	}
	return finalStates
}

// String returns a string representation of the automaton
func (fa *FiniteAutomaton) String() string {
	return fmt.Sprintf("FA(Q=%v, Σ=%v, q0=%v, F=%v)", 
		fa.GetStates(), fa.GetAlphabet(), fa.InitialState, fa.GetFinalStates())
}
