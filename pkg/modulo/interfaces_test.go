package modulo

import (
	"strings"
	"testing"
)

// TestBinaryStringValidator tests the binary string validation functionality.
func TestBinaryStringValidator(t *testing.T) {
	validator := &BinaryStringValidator{}

	t.Run("valid_inputs", func(t *testing.T) {
		validInputs := []string{
			"0",
			"1",
			"01",
			"10",
			"101010",
			"111111",
			"000000",
			"1010101010101010",
			strings.Repeat("1", 100),
			strings.Repeat("0", 100),
		}

		for _, input := range validInputs {
			t.Run(input, func(t *testing.T) {
				err := validator.Validate(input)
				if err != nil {
					t.Errorf("Validate(%q) returned error: %v", input, err)
				}
			})
		}
	})

	t.Run("invalid_inputs", func(t *testing.T) {
		invalidInputs := []struct {
			input       string
			description string
		}{
			{"", "empty string"},
			{"2", "contains digit 2"},
			{"01a", "contains letter a"},
			{"10 1", "contains space"},
			{"1.0", "contains dot"},
			{"1-0", "contains dash"},
			{"abc", "all letters"},
			{"012", "contains digit 2"},
			{"1\n0", "contains newline"},
			{"1\t0", "contains tab"},
			{"101a101", "letter in middle"},
			{"3", "contains digit 3"},
			{"9", "contains digit 9"},
			{"A", "uppercase letter"},
			{"Z", "uppercase letter Z"},
		}

		for _, tc := range invalidInputs {
			t.Run(tc.description, func(t *testing.T) {
				err := validator.Validate(tc.input)
				if err == nil {
					t.Errorf("Validate(%q) should have returned an error for %s", tc.input, tc.description)
				}
			})
		}
	})

	t.Run("error_messages", func(t *testing.T) {
		// Test that error messages are informative
		err := validator.Validate("")
		if err == nil || !strings.Contains(err.Error(), "empty") {
			t.Errorf("Empty string error should mention 'empty', got: %v", err)
		}

		err = validator.Validate("01a")
		if err == nil || !strings.Contains(err.Error(), "position 2") {
			t.Errorf("Invalid character error should mention position, got: %v", err)
		}

		err = validator.Validate("01a")
		if err == nil || !strings.Contains(err.Error(), "'a'") {
			t.Errorf("Invalid character error should mention the character, got: %v", err)
		}
	})
}

// TestConsoleTracer tests the console tracing functionality.
func TestConsoleTracer(t *testing.T) {
	t.Run("enabled_tracer", func(t *testing.T) {
		tracer := NewConsoleTracer(true)

		// These methods should not panic when called
		tracer.TraceInitial("S0")
		tracer.TraceStep(1, "S0", "1", "S1")
		tracer.TraceFinal("S1", 1)
		tracer.Reset()

		// Test SetEnabled
		tracer.SetEnabled(false)
		tracer.TraceStep(2, "S1", "0", "S2") // Should not output anything
	})

	t.Run("disabled_tracer", func(t *testing.T) {
		tracer := NewConsoleTracer(false)

		// These methods should not panic when called
		tracer.TraceInitial("S0")
		tracer.TraceStep(1, "S0", "1", "S1")
		tracer.TraceFinal("S1", 1)
		tracer.Reset()
	})

	t.Run("toggle_enabled", func(t *testing.T) {
		tracer := NewConsoleTracer(false)

		// Enable tracing
		tracer.SetEnabled(true)
		tracer.TraceStep(1, "S0", "1", "S1")

		// Disable tracing
		tracer.SetEnabled(false)
		tracer.TraceStep(2, "S1", "0", "S2")
	})
}

// TestModuloCalculatorInterface tests that our implementations satisfy the interface.
func TestModuloCalculatorInterface(t *testing.T) {
	t.Run("standard_calculator_implements_interface", func(t *testing.T) {
		var calc ModuloCalculator = NewStandardModuloCalculator()

		// Test interface methods
		name := calc.Name()
		if name == "" {
			t.Error("Name() should return non-empty string")
		}

		result, err := calc.Calculate("101")
		if err != nil {
			t.Fatalf("Calculate() returned error: %v", err)
		}
		if result < 0 || result > 2 {
			t.Errorf("Calculate() returned %d, expected value between 0 and 2", result)
		}

		result, err = calc.CalculateWithTrace("101")
		if err != nil {
			t.Fatalf("CalculateWithTrace() returned error: %v", err)
		}
		if result < 0 || result > 2 {
			t.Errorf("CalculateWithTrace() returned %d, expected value between 0 and 2", result)
		}
	})

	t.Run("advanced_calculator_implements_interface", func(t *testing.T) {
		calc, err := NewAdvancedModuloCalculator()
		if err != nil {
			t.Fatalf("Failed to create advanced calculator: %v", err)
		}

		var calcInterface ModuloCalculator = calc

		// Test interface methods
		name := calcInterface.Name()
		if name == "" {
			t.Error("Name() should return non-empty string")
		}

		result, err := calcInterface.Calculate("101")
		if err != nil {
			t.Fatalf("Calculate() returned error: %v", err)
		}
		if result < 0 || result > 2 {
			t.Errorf("Calculate() returned %d, expected value between 0 and 2", result)
		}

		result, err = calcInterface.CalculateWithTrace("101")
		if err != nil {
			t.Fatalf("CalculateWithTrace() returned error: %v", err)
		}
		if result < 0 || result > 2 {
			t.Errorf("CalculateWithTrace() returned %d, expected value between 0 and 2", result)
		}
	})
}

// TestStateToRemainder tests the state to remainder conversion.
func TestStateToRemainder(t *testing.T) {
	testCases := []struct {
		state    State
		expected int
		name     string
	}{
		{S0, 0, "S0_to_0"},
		{S1, 1, "S1_to_1"},
		{S2, 2, "S2_to_2"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.state.ToRemainder()
			if result != tc.expected {
				t.Errorf("State(%v).ToRemainder() = %d, expected %d", tc.state, result, tc.expected)
			}
		})
	}
}

// TestModThreeStateToRemainder tests the ModThreeState to remainder conversion.
func TestModThreeStateToRemainder(t *testing.T) {
	testCases := []struct {
		state    ModThreeState
		expected int
		name     string
	}{
		{ModS0, 0, "ModS0_to_0"},
		{ModS1, 1, "ModS1_to_1"},
		{ModS2, 2, "ModS2_to_2"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.state.ToRemainder()
			if result != tc.expected {
				t.Errorf("ModThreeState(%v).ToRemainder() = %d, expected %d", tc.state, result, tc.expected)
			}
		})
	}
}

// TestStateString tests the string representation of states.
func TestStateString(t *testing.T) {
	testCases := []struct {
		state    State
		expected string
		name     string
	}{
		{S0, "S0", "S0_string"},
		{S1, "S1", "S1_string"},
		{S2, "S2", "S2_string"},
		{State(99), "Unknown(99)", "unknown_state"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.state.String()
			if result != tc.expected {
				t.Errorf("State(%v).String() = %q, expected %q", tc.state, result, tc.expected)
			}
		})
	}
}

// TestCalculatorConfiguration tests the configuration methods.
func TestCalculatorConfiguration(t *testing.T) {
	t.Run("standard_calculator_configuration", func(t *testing.T) {
		calc := NewStandardModuloCalculator()

		// Test custom tracer
		customTracer := NewConsoleTracer(true)
		calc.SetTracer(customTracer)

		// Test custom validator
		customValidator := &BinaryStringValidator{}
		calc.SetValidator(customValidator)

		// Test that calculator still works after configuration
		result, err := calc.Calculate("101")
		if err != nil {
			t.Fatalf("Calculate() after configuration returned error: %v", err)
		}
		if result < 0 || result > 2 {
			t.Errorf("Calculate() after configuration returned %d, expected value between 0 and 2", result)
		}

		// Test transition table
		table := calc.GetCurrentTransitionTable()
		if len(table) != 3 {
			t.Errorf("GetCurrentTransitionTable() returned %d states, expected 3", len(table))
		}

		// Verify specific transitions
		if table["S0"]["0"] != "S0" {
			t.Errorf("Transition S0,0 = %s, expected S0", table["S0"]["0"])
		}
		if table["S0"]["1"] != "S1" {
			t.Errorf("Transition S0,1 = %s, expected S1", table["S0"]["1"])
		}
	})

	t.Run("advanced_calculator_configuration", func(t *testing.T) {
		calc, err := NewAdvancedModuloCalculator()
		if err != nil {
			t.Fatalf("Failed to create advanced calculator: %v", err)
		}

		// Test custom tracer
		customTracer := NewConsoleTracer(true)
		calc.SetTracer(customTracer)

		// Test custom validator
		customValidator := &BinaryStringValidator{}
		calc.SetValidator(customValidator)

		// Test that calculator still works after configuration
		result, err := calc.Calculate("101")
		if err != nil {
			t.Fatalf("Calculate() after configuration returned error: %v", err)
		}
		if result < 0 || result > 2 {
			t.Errorf("Calculate() after configuration returned %d, expected value between 0 and 2", result)
		}

		// Test automaton access
		automaton := calc.GetAutomaton()
		if automaton == nil {
			t.Error("GetAutomaton() returned nil")
		}

		// Test verification method
		err = calc.VerifyAgainstBuiltinModulo("101")
		if err != nil {
			t.Errorf("VerifyAgainstBuiltinModulo() returned error: %v", err)
		}
	})
}
