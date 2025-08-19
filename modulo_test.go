package main

import (
	"strconv"
	"testing"
)

// TestModThreeStandard tests the standard implementation
func TestModThreeStandard(t *testing.T) {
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
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ModThree(tc.input)
			if err != nil {
				t.Fatalf("ModThree(%s) returned error: %v", tc.input, err)
			}
			
			if result != tc.expected {
				t.Errorf("ModThree(%s) = %d, expected %d", tc.input, result, tc.expected)
			}
		})
	}
}

// TestModThreeAdvanced tests the advanced implementation
func TestModThreeAdvanced(t *testing.T) {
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
	}
	
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := ModThreeAdvanced(tc.input)
			if err != nil {
				t.Fatalf("ModThreeAdvanced(%s) returned error: %v", tc.input, err)
			}
			
			if result != tc.expected {
				t.Errorf("ModThreeAdvanced(%s) = %d, expected %d", tc.input, result, tc.expected)
			}
		})
	}
}

// TestBothImplementationsMatch ensures both implementations give the same results
func TestBothImplementationsMatch(t *testing.T) {
	testCases := []string{
		"0", "1", "10", "11", "100", "101", "110", "111",
		"1000", "1001", "1010", "1011", "1100", "1101", "1110", "1111",
		"10000", "10001", "10010", "10011", "10100", "10101", "10110", "10111",
		"11000", "11001", "11010", "11011", "11100", "11101", "11110", "11111",
	}
	
	for _, input := range testCases {
		t.Run(input, func(t *testing.T) {
			standardResult, err1 := ModThree(input)
			advancedResult, err2 := ModThreeAdvanced(input)
			
			if err1 != nil {
				t.Fatalf("ModThree(%s) returned error: %v", input, err1)
			}
			
			if err2 != nil {
				t.Fatalf("ModThreeAdvanced(%s) returned error: %v", input, err2)
			}
			
			if standardResult != advancedResult {
				t.Errorf("Results don't match for %s: standard=%d, advanced=%d", 
					input, standardResult, advancedResult)
			}
		})
	}
}

// TestAgainstBuiltinModulo verifies results against Go's built-in modulo operator
func TestAgainstBuiltinModulo(t *testing.T) {
	testCases := []string{
		"0", "1", "10", "11", "100", "101", "110", "111",
		"1000", "1001", "1010", "1011", "1100", "1101", "1110", "1111",
		"10000", "10001", "10010", "10011", "10100", "10101", "10110", "10111",
		"11000", "11001", "11010", "11011", "11100", "11101", "11110", "11111",
		"100000000", "101010101", "111111111", "1000000001",
	}
	
	for _, input := range testCases {
		t.Run(input, func(t *testing.T) {
			// Convert to decimal and calculate expected result
			decimal, err := strconv.ParseInt(input, 2, 64)
			if err != nil {
				t.Fatalf("Failed to parse binary string %s: %v", input, err)
			}
			expected := int(decimal % 3)
			
			// Test standard implementation
			standardResult, err := ModThree(input)
			if err != nil {
				t.Fatalf("ModThree(%s) returned error: %v", input, err)
			}
			
			if standardResult != expected {
				t.Errorf("ModThree(%s): got %d, expected %d (decimal %d)", 
					input, standardResult, expected, decimal)
			}
			
			// Test advanced implementation
			advancedResult, err := ModThreeAdvanced(input)
			if err != nil {
				t.Fatalf("ModThreeAdvanced(%s) returned error: %v", input, err)
			}
			
			if advancedResult != expected {
				t.Errorf("ModThreeAdvanced(%s): got %d, expected %d (decimal %d)", 
					input, advancedResult, expected, decimal)
			}
		})
	}
}

// TestInvalidInput tests error handling for invalid inputs
func TestInvalidInput(t *testing.T) {
	invalidInputs := []string{
		"", // empty string
		"2", // invalid character
		"01a", // contains letter
		"10 1", // contains space
		"1.0", // contains dot
		"1-0", // contains dash
	}
	
	for _, input := range invalidInputs {
		t.Run("standard_"+input, func(t *testing.T) {
			_, err := ModThree(input)
			if err == nil {
				t.Errorf("ModThree(%s) should have returned an error", input)
			}
		})
		
		t.Run("advanced_"+input, func(t *testing.T) {
			_, err := ModThreeAdvanced(input)
			if err == nil {
				t.Errorf("ModThreeAdvanced(%s) should have returned an error", input)
			}
		})
	}
}

// TestExamplesFromDescription tests the specific examples from the exercise description
func TestExamplesFromDescription(t *testing.T) {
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
			result, err := ModThree(example.input)
			if err != nil {
				t.Fatalf("ModThree(%s) returned error: %v", example.input, err)
			}
			
			if result != example.expected {
				t.Errorf("ModThree(%s) = %d, expected %d", example.input, result, example.expected)
			}
		})
		
		t.Run("advanced_"+example.name, func(t *testing.T) {
			result, err := ModThreeAdvanced(example.input)
			if err != nil {
				t.Fatalf("ModThreeAdvanced(%s) returned error: %v", example.input, err)
			}
			
			if result != example.expected {
				t.Errorf("ModThreeAdvanced(%s) = %d, expected %d", example.input, result, example.expected)
			}
		})
	}
}

// BenchmarkModThreeStandard benchmarks the standard implementation
func BenchmarkModThreeStandard(b *testing.B) {
	input := "1111000011110000111100001111"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ModThree(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkModThreeAdvanced benchmarks the advanced implementation
func BenchmarkModThreeAdvanced(b *testing.B) {
	input := "1111000011110000111100001111"
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ModThreeAdvanced(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}
