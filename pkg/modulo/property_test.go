package modulo

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestPropertyBasedModuloCalculation tests properties that should hold for any valid input.
func TestPropertyBasedModuloCalculation(t *testing.T) {
	standardCalc := NewStandardModuloCalculator()
	advancedCalc, err := NewAdvancedModuloCalculator()
	if err != nil {
		t.Fatalf("Failed to create advanced calculator: %v", err)
	}

	rand.Seed(time.Now().UnixNano())

	// Property 1: Result should always be 0, 1, or 2
	t.Run("result_in_valid_range", func(t *testing.T) {
		for i := 0; i < 1000; i++ {
			input := generateRandomValidBinary(rand.Intn(50) + 1)

			standardResult, err := standardCalc.Calculate(input)
			if err != nil {
				t.Fatalf("Standard calculation failed for %s: %v", input, err)
			}

			advancedResult, err := advancedCalc.Calculate(input)
			if err != nil {
				t.Fatalf("Advanced calculation failed for %s: %v", input, err)
			}

			if standardResult < 0 || standardResult > 2 {
				t.Errorf("Standard result %d out of range [0,2] for input %s", standardResult, input)
			}

			if advancedResult < 0 || advancedResult > 2 {
				t.Errorf("Advanced result %d out of range [0,2] for input %s", advancedResult, input)
			}
		}
	})

	// Property 2: Both implementations should give identical results
	t.Run("implementations_agree", func(t *testing.T) {
		for i := 0; i < 1000; i++ {
			input := generateRandomValidBinary(rand.Intn(50) + 1)

			standardResult, err1 := standardCalc.Calculate(input)
			advancedResult, err2 := advancedCalc.Calculate(input)

			if err1 != nil {
				t.Fatalf("Standard calculation failed for %s: %v", input, err1)
			}

			if err2 != nil {
				t.Fatalf("Advanced calculation failed for %s: %v", input, err2)
			}

			if standardResult != advancedResult {
				t.Errorf("Implementations disagree for %s: standard=%d, advanced=%d",
					input, standardResult, advancedResult)
			}
		}
	})

	// Property 3: Results should match built-in modulo operation
	t.Run("matches_builtin_modulo", func(t *testing.T) {
		for i := 0; i < 1000; i++ {
			input := generateRandomValidBinary(rand.Intn(30) + 1) // Limit to 30 bits to avoid overflow

			decimal, err := strconv.ParseInt(input, 2, 64)
			if err != nil {
				continue // Skip if conversion fails
			}

			expected := int(decimal % 3)

			standardResult, err := standardCalc.Calculate(input)
			if err != nil {
				t.Fatalf("Standard calculation failed for %s: %v", input, err)
			}

			if standardResult != expected {
				t.Errorf("Standard result %d doesn't match builtin %d for %s (decimal %d)",
					standardResult, expected, input, decimal)
			}
		}
	})

	// Property 4: Trace and non-trace versions should give same results
	t.Run("trace_consistency", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			input := generateRandomValidBinary(rand.Intn(20) + 1)

			standardResult, err1 := standardCalc.Calculate(input)
			standardTraceResult, err2 := standardCalc.CalculateWithTrace(input)

			if err1 != nil {
				t.Fatalf("Standard calculation failed for %s: %v", input, err1)
			}

			if err2 != nil {
				t.Fatalf("Standard trace calculation failed for %s: %v", input, err2)
			}

			if standardResult != standardTraceResult {
				t.Errorf("Standard trace inconsistency for %s: normal=%d, trace=%d",
					input, standardResult, standardTraceResult)
			}

			advancedResult, err1 := advancedCalc.Calculate(input)
			advancedTraceResult, err2 := advancedCalc.CalculateWithTrace(input)

			if err1 != nil {
				t.Fatalf("Advanced calculation failed for %s: %v", input, err1)
			}

			if err2 != nil {
				t.Fatalf("Advanced trace calculation failed for %s: %v", input, err2)
			}

			if advancedResult != advancedTraceResult {
				t.Errorf("Advanced trace inconsistency for %s: normal=%d, trace=%d",
					input, advancedResult, advancedTraceResult)
			}
		}
	})
}

// TestPropertyBasedInputValidation tests properties of input validation.
func TestPropertyBasedInputValidation(t *testing.T) {
	validator := &BinaryStringValidator{}

	// Property 1: Valid binary strings should always pass validation
	t.Run("valid_binary_always_passes", func(t *testing.T) {
		for i := 0; i < 1000; i++ {
			input := generateRandomValidBinary(rand.Intn(100) + 1)

			err := validator.Validate(input)
			if err != nil {
				t.Errorf("Valid binary string %s failed validation: %v", input, err)
			}
		}
	})

	// Property 2: Strings with invalid characters should always fail
	t.Run("invalid_characters_always_fail", func(t *testing.T) {
		invalidChars := []rune{'2', '3', '4', '5', '6', '7', '8', '9', 'a', 'b', 'c', 'A', 'B', 'C', ' ', '\t', '\n', '.', '-', '+'}

		for i := 0; i < 100; i++ {
			// Create a valid binary string
			validPart := generateRandomValidBinary(rand.Intn(10) + 1)

			// Insert an invalid character at a random position
			invalidChar := invalidChars[rand.Intn(len(invalidChars))]
			position := rand.Intn(len(validPart) + 1)

			invalidInput := validPart[:position] + string(invalidChar) + validPart[position:]

			err := validator.Validate(invalidInput)
			if err == nil {
				t.Errorf("Invalid string %s should have failed validation", invalidInput)
			}
		}
	})

	// Property 3: Empty string should always fail
	t.Run("empty_string_always_fails", func(t *testing.T) {
		err := validator.Validate("")
		if err == nil {
			t.Error("Empty string should have failed validation")
		}
	})
}

// TestPropertyBasedStateTransitions tests properties of state transitions.
func TestPropertyBasedStateTransitions(t *testing.T) {
	calc := NewStandardModuloCalculator()

	// Property 1: Single bit transitions should follow the state diagram
	t.Run("single_bit_transitions", func(t *testing.T) {
		// Test all possible single-bit transitions from each state
		testCases := []struct {
			initial  string
			bit      string
			expected int
		}{
			// From S0 (remainder 0)
			{"", "0", 0},  // S0 + 0 -> S0
			{"", "1", 1},  // S0 + 1 -> S1
			// From S1 (remainder 1)
			{"1", "0", 2}, // S1 + 0 -> S2
			{"1", "1", 0}, // S1 + 1 -> S0
			// From S2 (remainder 2)
			{"10", "0", 1}, // S2 + 0 -> S1
			{"10", "1", 2}, // S2 + 1 -> S2
		}

		for _, tc := range testCases {
			input := tc.initial + tc.bit
			result, err := calc.Calculate(input)
			if err != nil {
				t.Fatalf("Calculate(%s) failed: %v", input, err)
			}

			if result != tc.expected {
				t.Errorf("Transition test failed: input=%s, got=%d, expected=%d",
					input, result, tc.expected)
			}
		}
	})

	// Property 2: Appending bits should follow mathematical properties
	t.Run("bit_appending_properties", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			baseInput := generateRandomValidBinary(rand.Intn(20) + 1)
			baseResult, err := calc.Calculate(baseInput)
			if err != nil {
				t.Fatalf("Calculate(%s) failed: %v", baseInput, err)
			}

			// Appending '0' is equivalent to multiplying by 2
			input0 := baseInput + "0"
			result0, err := calc.Calculate(input0)
			if err != nil {
				t.Fatalf("Calculate(%s) failed: %v", input0, err)
			}

			expected0 := (baseResult * 2) % 3
			if result0 != expected0 {
				t.Errorf("Appending '0' property failed: base=%s(%d), result=%d, expected=%d",
					baseInput, baseResult, result0, expected0)
			}

			// Appending '1' is equivalent to multiplying by 2 and adding 1
			input1 := baseInput + "1"
			result1, err := calc.Calculate(input1)
			if err != nil {
				t.Fatalf("Calculate(%s) failed: %v", input1, err)
			}

			expected1 := (baseResult*2 + 1) % 3
			if result1 != expected1 {
				t.Errorf("Appending '1' property failed: base=%s(%d), result=%d, expected=%d",
					baseInput, baseResult, result1, expected1)
			}
		}
	})
}

// TestPropertyBasedEdgeCases tests edge cases and boundary conditions.
func TestPropertyBasedEdgeCases(t *testing.T) {
	standardCalc := NewStandardModuloCalculator()
	advancedCalc, err := NewAdvancedModuloCalculator()
	if err != nil {
		t.Fatalf("Failed to create advanced calculator: %v", err)
	}

	// Property 1: Very long strings should still work correctly
	t.Run("very_long_strings", func(t *testing.T) {
		for length := 100; length <= 1000; length += 100 {
			input := generateRandomValidBinary(length)

			standardResult, err := standardCalc.Calculate(input)
			if err != nil {
				t.Fatalf("Standard calculation failed for length %d: %v", length, err)
			}

			advancedResult, err := advancedCalc.Calculate(input)
			if err != nil {
				t.Fatalf("Advanced calculation failed for length %d: %v", length, err)
			}

			if standardResult != advancedResult {
				t.Errorf("Long string disagreement at length %d: standard=%d, advanced=%d",
					length, standardResult, advancedResult)
			}
		}
	})

	// Property 2: Strings of all same character should have predictable results
	t.Run("homogeneous_strings", func(t *testing.T) {
		for length := 1; length <= 100; length++ {
			// All zeros
			allZeros := strings.Repeat("0", length)
			result, err := standardCalc.Calculate(allZeros)
			if err != nil {
				t.Fatalf("Calculate failed for all zeros length %d: %v", length, err)
			}
			if result != 0 {
				t.Errorf("All zeros should give remainder 0, got %d for length %d", result, length)
			}

			// All ones - should follow pattern based on geometric series
			allOnes := strings.Repeat("1", length)
			result, err = standardCalc.Calculate(allOnes)
			if err != nil {
				t.Fatalf("Calculate failed for all ones length %d: %v", length, err)
			}

			// Verify against mathematical formula for geometric series
			// Sum of 2^i from i=0 to n-1 = (2^n - 1)
			// We need to compute (2^n - 1) mod 3
			expected := computeAllOnesModulo(length)
			if result != expected {
				t.Errorf("All ones length %d: got %d, expected %d", length, result, expected)
			}
		}
	})
}

// generateRandomValidBinary creates a random valid binary string.
func generateRandomValidBinary(length int) string {
	var sb strings.Builder
	sb.Grow(length)

	for i := 0; i < length; i++ {
		if rand.Intn(2) == 0 {
			sb.WriteByte('0')
		} else {
			sb.WriteByte('1')
		}
	}

	return sb.String()
}

// computeAllOnesModulo computes (2^n - 1) mod 3 efficiently.
func computeAllOnesModulo(n int) int {
	// Use the fact that 2^n mod 3 follows a pattern: 2, 1, 2, 1, ...
	// So (2^n - 1) mod 3 follows: 1, 0, 1, 0, ...
	if n%2 == 1 {
		return 1
	}
	return 0
}
