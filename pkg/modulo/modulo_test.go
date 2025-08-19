package modulo

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestStandardModuloCalculator tests the standard implementation comprehensively.
func TestStandardModuloCalculator(t *testing.T) {
	calc := NewStandardModuloCalculator()

	testCases := []struct {
		input    string
		expected int
		name     string
	}{
		{"0", 0, "zero"},
		{"1", 1, "one"},
		{"10", 2, "two"},
		{"11", 0, "three"},
		{"100", 1, "four"},
		{"101", 2, "five"},
		{"110", 0, "six"},
		{"111", 1, "seven"},
		{"1000", 2, "eight"},
		{"1001", 0, "nine"},
		{"1010", 1, "ten"},
		{"1011", 2, "eleven"},
		{"1100", 0, "twelve"},
		{"1101", 1, "thirteen"},
		{"1110", 2, "fourteen"},
		{"1111", 0, "fifteen"},
		{"10000", 1, "sixteen"},
		{"11111111", 0, "255"},
		{"100000000", 1, "256"},
		{"1111111111111111", 0, "65535"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := calc.Calculate(tc.input)
			if err != nil {
				t.Fatalf("Calculate(%s) returned error: %v", tc.input, err)
			}

			if result != tc.expected {
				t.Errorf("Calculate(%s) = %d, expected %d", tc.input, result, tc.expected)
			}
		})
	}
}

// TestAdvancedModuloCalculator tests the advanced implementation comprehensively.
func TestAdvancedModuloCalculator(t *testing.T) {
	calc, err := NewAdvancedModuloCalculator()
	if err != nil {
		t.Fatalf("Failed to create advanced calculator: %v", err)
	}

	testCases := []struct {
		input    string
		expected int
		name     string
	}{
		{"0", 0, "zero"},
		{"1", 1, "one"},
		{"10", 2, "two"},
		{"11", 0, "three"},
		{"100", 1, "four"},
		{"101", 2, "five"},
		{"110", 0, "six"},
		{"111", 1, "seven"},
		{"1000", 2, "eight"},
		{"1001", 0, "nine"},
		{"1010", 1, "ten"},
		{"1011", 2, "eleven"},
		{"1100", 0, "twelve"},
		{"1101", 1, "thirteen"},
		{"1110", 2, "fourteen"},
		{"1111", 0, "fifteen"},
		{"10000", 1, "sixteen"},
		{"11111111", 0, "255"},
		{"100000000", 1, "256"},
		{"1111111111111111", 0, "65535"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := calc.Calculate(tc.input)
			if err != nil {
				t.Fatalf("Calculate(%s) returned error: %v", tc.input, err)
			}

			if result != tc.expected {
				t.Errorf("Calculate(%s) = %d, expected %d", tc.input, result, tc.expected)
			}
		})
	}
}

// TestCalculateWithTrace tests the tracing functionality.
func TestCalculateWithTrace(t *testing.T) {
	standardCalc := NewStandardModuloCalculator()
	advancedCalc, err := NewAdvancedModuloCalculator()
	if err != nil {
		t.Fatalf("Failed to create advanced calculator: %v", err)
	}

	testCases := []string{"110", "1010", "1101", "1111"}

	for _, input := range testCases {
		t.Run("standard_"+input, func(t *testing.T) {
			result, err := standardCalc.CalculateWithTrace(input)
			if err != nil {
				t.Fatalf("CalculateWithTrace(%s) returned error: %v", input, err)
			}

			// Verify result matches non-trace version
			expectedResult, err := standardCalc.Calculate(input)
			if err != nil {
				t.Fatalf("Calculate(%s) returned error: %v", input, err)
			}

			if result != expectedResult {
				t.Errorf("CalculateWithTrace(%s) = %d, but Calculate(%s) = %d", input, result, input, expectedResult)
			}
		})

		t.Run("advanced_"+input, func(t *testing.T) {
			result, err := advancedCalc.CalculateWithTrace(input)
			if err != nil {
				t.Fatalf("CalculateWithTrace(%s) returned error: %v", input, err)
			}

			// Verify result matches non-trace version
			expectedResult, err := advancedCalc.Calculate(input)
			if err != nil {
				t.Fatalf("Calculate(%s) returned error: %v", input, err)
			}

			if result != expectedResult {
				t.Errorf("CalculateWithTrace(%s) = %d, but Calculate(%s) = %d", input, result, input, expectedResult)
			}
		})
	}
}

// TestBothImplementationsMatch ensures both implementations give identical results.
func TestBothImplementationsMatch(t *testing.T) {
	standardCalc := NewStandardModuloCalculator()
	advancedCalc, err := NewAdvancedModuloCalculator()
	if err != nil {
		t.Fatalf("Failed to create advanced calculator: %v", err)
	}

	// Test a comprehensive set of inputs
	testInputs := generateTestInputs(t, 100)

	for _, input := range testInputs {
		t.Run(input, func(t *testing.T) {
			standardResult, err1 := standardCalc.Calculate(input)
			advancedResult, err2 := advancedCalc.Calculate(input)

			if err1 != nil {
				t.Fatalf("Standard Calculate(%s) returned error: %v", input, err1)
			}

			if err2 != nil {
				t.Fatalf("Advanced Calculate(%s) returned error: %v", input, err2)
			}

			if standardResult != advancedResult {
				t.Errorf("Results don't match for %s: standard=%d, advanced=%d",
					input, standardResult, advancedResult)
			}
		})
	}
}

// TestAgainstBuiltinModulo verifies results against Go's built-in modulo operator.
func TestAgainstBuiltinModulo(t *testing.T) {
	standardCalc := NewStandardModuloCalculator()
	advancedCalc, err := NewAdvancedModuloCalculator()
	if err != nil {
		t.Fatalf("Failed to create advanced calculator: %v", err)
	}

	testInputs := generateTestInputs(t, 50)

	for _, input := range testInputs {
		t.Run(input, func(t *testing.T) {
			// Convert to decimal and calculate expected result
			decimal, err := strconv.ParseInt(input, 2, 64)
			if err != nil {
				t.Fatalf("Failed to parse binary string %s: %v", input, err)
			}
			expected := int(decimal % 3)

			// Test standard implementation
			standardResult, err := standardCalc.Calculate(input)
			if err != nil {
				t.Fatalf("Standard Calculate(%s) returned error: %v", input, err)
			}

			if standardResult != expected {
				t.Errorf("Standard Calculate(%s): got %d, expected %d (decimal %d)",
					input, standardResult, expected, decimal)
			}

			// Test advanced implementation
			advancedResult, err := advancedCalc.Calculate(input)
			if err != nil {
				t.Fatalf("Advanced Calculate(%s) returned error: %v", input, err)
			}

			if advancedResult != expected {
				t.Errorf("Advanced Calculate(%s): got %d, expected %d (decimal %d)",
					input, advancedResult, expected, decimal)
			}
		})
	}
}

// generateTestInputs creates a diverse set of test inputs including edge cases.
func generateTestInputs(t *testing.T, count int) []string {
	t.Helper()

	var inputs []string

	// Add specific edge cases
	edgeCases := []string{
		"0", "1", "10", "11", "100", "101", "110", "111",
		"1000", "1001", "1010", "1011", "1100", "1101", "1110", "1111",
		"10000", "10001", "10010", "10011", "10100", "10101", "10110", "10111",
		"11000", "11001", "11010", "11011", "11100", "11101", "11110", "11111",
		"100000000", "101010101", "111111111", "1000000001",
		strings.Repeat("1", 20),       // Long string of 1s
		strings.Repeat("0", 15) + "1", // Long string of 0s with trailing 1
		"1" + strings.Repeat("0", 19), // 1 followed by many 0s
	}

	inputs = append(inputs, edgeCases...)

	// Generate random inputs
	rand.Seed(time.Now().UnixNano())
	for i := len(inputs); i < count; i++ {
		length := rand.Intn(20) + 1 // Random length between 1 and 20
		binary := generateRandomBinary(length)
		inputs = append(inputs, binary)
	}

	return inputs
}

// generateRandomBinary creates a random binary string of specified length.
func generateRandomBinary(length int) string {
	var sb strings.Builder
	for i := 0; i < length; i++ {
		if rand.Intn(2) == 0 {
			sb.WriteByte('0')
		} else {
			sb.WriteByte('1')
		}
	}
	return sb.String()
}

// TestInvalidInput tests error handling for invalid inputs.
func TestInvalidInput(t *testing.T) {
	standardCalc := NewStandardModuloCalculator()
	advancedCalc, err := NewAdvancedModuloCalculator()
	if err != nil {
		t.Fatalf("Failed to create advanced calculator: %v", err)
	}

	invalidInputs := []struct {
		input       string
		description string
	}{
		{"", "empty string"},
		{"2", "invalid character 2"},
		{"01a", "contains letter a"},
		{"10 1", "contains space"},
		{"1.0", "contains dot"},
		{"1-0", "contains dash"},
		{"abc", "all letters"},
		{"012", "contains digit 2"},
		{"1\n0", "contains newline"},
		{"1\t0", "contains tab"},
	}

	for _, tc := range invalidInputs {
		t.Run("standard_"+tc.description, func(t *testing.T) {
			_, err := standardCalc.Calculate(tc.input)
			if err == nil {
				t.Errorf("Standard Calculate(%q) should have returned an error for %s", tc.input, tc.description)
			}
		})

		t.Run("advanced_"+tc.description, func(t *testing.T) {
			_, err := advancedCalc.Calculate(tc.input)
			if err == nil {
				t.Errorf("Advanced Calculate(%q) should have returned an error for %s", tc.input, tc.description)
			}
		})
	}
}

// TestExamplesFromDescription tests the specific examples from the exercise description.
func TestExamplesFromDescription(t *testing.T) {
	standardCalc := NewStandardModuloCalculator()
	advancedCalc, err := NewAdvancedModuloCalculator()
	if err != nil {
		t.Fatalf("Failed to create advanced calculator: %v", err)
	}

	examples := []struct {
		input    string
		expected int
		name     string
	}{
		{"1101", 1, "thirteen_example"},
		{"1110", 2, "fourteen_example"},
		{"1111", 0, "fifteen_example"},
		{"110", 0, "example_1"},
		{"1010", 1, "example_2"},
	}

	for _, example := range examples {
		t.Run("standard_"+example.name, func(t *testing.T) {
			result, err := standardCalc.Calculate(example.input)
			if err != nil {
				t.Fatalf("Standard Calculate(%s) returned error: %v", example.input, err)
			}

			if result != example.expected {
				t.Errorf("Standard Calculate(%s) = %d, expected %d", example.input, result, example.expected)
			}
		})

		t.Run("advanced_"+example.name, func(t *testing.T) {
			result, err := advancedCalc.Calculate(example.input)
			if err != nil {
				t.Fatalf("Advanced Calculate(%s) returned error: %v", example.input, err)
			}

			if result != example.expected {
				t.Errorf("Advanced Calculate(%s) = %d, expected %d", example.input, result, example.expected)
			}
		})
	}
}
