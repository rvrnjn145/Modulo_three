package automaton

import (
	"testing"
)

// TestFiniteAutomatonCreation tests the creation of finite automata.
func TestFiniteAutomatonCreation(t *testing.T) {
	t.Run("valid_configuration", func(t *testing.T) {
		config := AutomatonConfig{
			States:       []StateID{"S0", "S1", "S2"},
			Alphabet:     []Symbol{'0', '1'},
			InitialState: StateID("S0"),
			FinalStates:  []StateID{"S0", "S1", "S2"},
			TransitionFunc: func(state StateID, symbol Symbol) StateID {
				return "S0" // Simple transition for testing
			},
			Name: "Test Automaton",
		}

		fa, err := NewFiniteAutomaton(config)
		if err != nil {
			t.Fatalf("NewFiniteAutomaton() returned error: %v", err)
		}

		if fa.GetName() != "Test Automaton" {
			t.Errorf("GetName() = %s, expected 'Test Automaton'", fa.GetName())
		}

		if fa.GetInitialState() != StateID("S0") {
			t.Errorf("GetInitialState() = %v, expected 'S0'", fa.GetInitialState())
		}
	})

	t.Run("invalid_configurations", func(t *testing.T) {
		testCases := []struct {
			name   string
			config AutomatonConfig
		}{
			{
				name: "empty_states",
				config: AutomatonConfig{
					States:         []StateID{},
					Alphabet:       []Symbol{'0', '1'},
					InitialState:   StateID("S0"),
					FinalStates:    []StateID{},
					TransitionFunc: func(state StateID, symbol Symbol) StateID { return "S0" },
				},
			},
			{
				name: "empty_alphabet",
				config: AutomatonConfig{
					States:         []StateID{"S0"},
					Alphabet:       []Symbol{},
					InitialState:   StateID("S0"),
					FinalStates:    []StateID{"S0"},
					TransitionFunc: func(state StateID, symbol Symbol) StateID { return "S0" },
				},
			},
			{
				name: "nil_transition_function",
				config: AutomatonConfig{
					States:         []StateID{"S0"},
					Alphabet:       []Symbol{'0'},
					InitialState:   StateID("S0"),
					FinalStates:    []StateID{"S0"},
					TransitionFunc: nil,
				},
			},
			{
				name: "initial_state_not_in_states",
				config: AutomatonConfig{
					States:         []StateID{"S0"},
					Alphabet:       []Symbol{'0'},
					InitialState:   StateID("S1"),
					FinalStates:    []StateID{"S0"},
					TransitionFunc: func(state StateID, symbol Symbol) StateID { return "S0" },
				},
			},
			{
				name: "final_state_not_in_states",
				config: AutomatonConfig{
					States:         []StateID{"S0"},
					Alphabet:       []Symbol{'0'},
					InitialState:   StateID("S0"),
					FinalStates:    []StateID{"S1"},
					TransitionFunc: func(state StateID, symbol Symbol) StateID { return "S0" },
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := NewFiniteAutomaton(tc.config)
				if err == nil {
					t.Errorf("NewFiniteAutomaton() should have returned an error for %s", tc.name)
				}
			})
		}
	})
}

// TestFiniteAutomatonProcessing tests the processing of input sequences.
func TestFiniteAutomatonProcessing(t *testing.T) {
	// Create a simple automaton that alternates between two states
	config := AutomatonConfig{
		States:       []StateID{"Even", "Odd"},
		Alphabet:     []Symbol{'1'},
		InitialState: StateID("Even"),
		FinalStates:  []StateID{"Even"},
		TransitionFunc: func(state StateID, symbol Symbol) StateID {
			if state == StateID("Even") {
				return StateID("Odd")
			}
			return StateID("Even")
		},
		Name: "Parity Checker",
	}

	fa, err := NewFiniteAutomaton(config)
	if err != nil {
		t.Fatalf("NewFiniteAutomaton() returned error: %v", err)
	}

	testCases := []struct {
		input    []Symbol
		expected StateID
		name     string
	}{
		{[]Symbol{}, StateID("Even"), "empty_input"},
		{[]Symbol{'1'}, StateID("Odd"), "single_input"},
		{[]Symbol{'1', '1'}, StateID("Even"), "double_input"},
		{[]Symbol{'1', '1', '1'}, StateID("Odd"), "triple_input"},
		{[]Symbol{'1', '1', '1', '1'}, StateID("Even"), "quadruple_input"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := fa.Process(tc.input)
			if err != nil {
				t.Fatalf("Process(%v) returned error: %v", tc.input, err)
			}

			if result != tc.expected {
				t.Errorf("Process(%v) = %v, expected %v", tc.input, result, tc.expected)
			}
		})
	}
}

// TestFiniteAutomatonProcessingWithTrace tests the tracing functionality.
func TestFiniteAutomatonProcessingWithTrace(t *testing.T) {
	config := AutomatonConfig{
		States:       []StateID{"S0", "S1"},
		Alphabet:     []Symbol{'a', 'b'},
		InitialState: StateID("S0"),
		FinalStates:  []StateID{"S1"},
		TransitionFunc: func(state StateID, symbol Symbol) StateID {
			if state == StateID("S0") && symbol == Symbol('a') {
				return StateID("S1")
			}
			return StateID("S0")
		},
		Name: "Simple Automaton",
	}

	fa, err := NewFiniteAutomaton(config)
	if err != nil {
		t.Fatalf("NewFiniteAutomaton() returned error: %v", err)
	}

	input := []Symbol{'a', 'b', 'a'}
	finalState, trace, err := fa.ProcessWithTrace(input)
	if err != nil {
		t.Fatalf("ProcessWithTrace(%v) returned error: %v", input, err)
	}

	if finalState != StateID("S1") {
		t.Errorf("ProcessWithTrace(%v) final state = %v, expected S1", input, finalState)
	}

	expectedTraceLength := len(input) + 1 // +1 for initial state
	if len(trace) != expectedTraceLength {
		t.Errorf("ProcessWithTrace(%v) trace length = %d, expected %d", input, len(trace), expectedTraceLength)
	}

	// Verify initial trace step
	if trace[0].Step != 0 {
		t.Errorf("Initial trace step = %d, expected 0", trace[0].Step)
	}

	if trace[0].CurrentState != StateID("S0") {
		t.Errorf("Initial trace current state = %v, expected S0", trace[0].CurrentState)
	}
}

// TestFiniteAutomatonAcceptance tests the acceptance functionality.
func TestFiniteAutomatonAcceptance(t *testing.T) {
	// Create an automaton that accepts strings ending with 'a'
	config := AutomatonConfig{
		States:       []StateID{"Start", "AcceptA"},
		Alphabet:     []Symbol{'a', 'b'},
		InitialState: StateID("Start"),
		FinalStates:  []StateID{"AcceptA"},
		TransitionFunc: func(state StateID, symbol Symbol) StateID {
			if symbol == Symbol('a') {
				return StateID("AcceptA")
			}
			return StateID("Start")
		},
		Name: "Ends with A",
	}

	fa, err := NewFiniteAutomaton(config)
	if err != nil {
		t.Fatalf("NewFiniteAutomaton() returned error: %v", err)
	}

	testCases := []struct {
		input    []Symbol
		expected bool
		name     string
	}{
		{[]Symbol{'a'}, true, "single_a"},
		{[]Symbol{'b'}, false, "single_b"},
		{[]Symbol{'a', 'b'}, false, "a_then_b"},
		{[]Symbol{'b', 'a'}, true, "b_then_a"},
		{[]Symbol{'a', 'b', 'a'}, true, "a_b_a"},
		{[]Symbol{'b', 'b', 'b'}, false, "all_b"},
		{[]Symbol{}, false, "empty"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := fa.Accept(tc.input)
			if err != nil {
				t.Fatalf("Accept(%v) returned error: %v", tc.input, err)
			}

			if result != tc.expected {
				t.Errorf("Accept(%v) = %v, expected %v", tc.input, result, tc.expected)
			}
		})
	}
}

// TestFiniteAutomatonErrorHandling tests error handling for invalid inputs.
func TestFiniteAutomatonErrorHandling(t *testing.T) {
	config := AutomatonConfig{
		States:       []StateID{"S0"},
		Alphabet:     []Symbol{'a'},
		InitialState: StateID("S0"),
		FinalStates:  []StateID{"S0"},
		TransitionFunc: func(state StateID, symbol Symbol) StateID {
			return StateID("S0")
		},
		Name: "Test Automaton",
	}

	fa, err := NewFiniteAutomaton(config)
	if err != nil {
		t.Fatalf("NewFiniteAutomaton() returned error: %v", err)
	}

	t.Run("invalid_symbol", func(t *testing.T) {
		_, err := fa.Process([]Symbol{'b'}) // 'b' is not in alphabet
		if err == nil {
			t.Error("Process() should have returned an error for invalid symbol")
		}
	})

	t.Run("invalid_transition_result", func(t *testing.T) {
		// Create automaton with transition function that returns invalid state
		badConfig := AutomatonConfig{
			States:       []StateID{"S0"},
			Alphabet:     []Symbol{'a'},
			InitialState: StateID("S0"),
			FinalStates:  []StateID{"S0"},
			TransitionFunc: func(state StateID, symbol Symbol) StateID {
				return StateID("InvalidState") // This state doesn't exist
			},
			Name: "Bad Automaton",
		}

		badFA, err := NewFiniteAutomaton(badConfig)
		if err != nil {
			t.Fatalf("NewFiniteAutomaton() returned error: %v", err)
		}

		_, err = badFA.Process([]Symbol{'a'})
		if err == nil {
			t.Error("Process() should have returned an error for invalid transition result")
		}
	})
}

// TestTraceStepString tests the string representation of trace steps.
func TestTraceStepString(t *testing.T) {
	testCases := []struct {
		step     TraceStep
		expected string
		name     string
	}{
		{
			step: TraceStep{
				Step:         0,
				CurrentState: "S0",
				Input:        nil,
				NextState:    "S0",
				Description:  "Initial state",
			},
			expected: "Step 0: S0 (Initial state)",
			name:     "initial_step",
		},
		{
			step: TraceStep{
				Step:         1,
				CurrentState: "S0",
				Input:        'a',
				NextState:    "S1",
				Description:  "Process symbol a",
			},
			expected: "Step 1: S0 --(97)--> S1",
			name:     "transition_step",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.step.String()
			if result != tc.expected {
				t.Errorf("TraceStep.String() = %q, expected %q", result, tc.expected)
			}
		})
	}
}

// TestFiniteAutomatonGetters tests the getter methods.
func TestFiniteAutomatonGetters(t *testing.T) {
	config := AutomatonConfig{
		States:       []StateID{"S0", "S1", "S2"},
		Alphabet:     []Symbol{'0', '1'},
		InitialState: StateID("S1"),
		FinalStates:  []StateID{"S0", "S2"},
		TransitionFunc: func(state StateID, symbol Symbol) StateID {
			return StateID("S0")
		},
		Name: "Test Automaton",
	}

	fa, err := NewFiniteAutomaton(config)
	if err != nil {
		t.Fatalf("NewFiniteAutomaton() returned error: %v", err)
	}

	// Test GetStates
	states := fa.GetStates()
	if len(states) != 3 {
		t.Errorf("GetStates() returned %d states, expected 3", len(states))
	}

	// Test GetAlphabet
	alphabet := fa.GetAlphabet()
	if len(alphabet) != 2 {
		t.Errorf("GetAlphabet() returned %d symbols, expected 2", len(alphabet))
	}

	// Test GetFinalStates
	finalStates := fa.GetFinalStates()
	if len(finalStates) != 2 {
		t.Errorf("GetFinalStates() returned %d final states, expected 2", len(finalStates))
	}

	// Test GetInitialState
	initialState := fa.GetInitialState()
	if initialState != StateID("S1") {
		t.Errorf("GetInitialState() = %v, expected S1", initialState)
	}

	// Test GetName
	name := fa.GetName()
	if name != "Test Automaton" {
		t.Errorf("GetName() = %q, expected 'Test Automaton'", name)
	}

	// Test String method
	str := fa.String()
	if str == "" {
		t.Error("String() returned empty string")
	}
}
