package modulo

import (
	"math/rand"
	"strings"
	"testing"
	"time"
)

// BenchmarkStandardCalculator benchmarks the standard implementation.
func BenchmarkStandardCalculator(b *testing.B) {
	calc := NewStandardModuloCalculator()
	inputs := generateBenchmarkInputs(100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		input := inputs[i%len(inputs)]
		_, err := calc.Calculate(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkAdvancedCalculator benchmarks the advanced implementation.
func BenchmarkAdvancedCalculator(b *testing.B) {
	calc, err := NewAdvancedModuloCalculator()
	if err != nil {
		b.Fatal(err)
	}
	inputs := generateBenchmarkInputs(100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		input := inputs[i%len(inputs)]
		_, err := calc.Calculate(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkStandardCalculatorWithTrace benchmarks the standard implementation with tracing.
func BenchmarkStandardCalculatorWithTrace(b *testing.B) {
	calc := NewStandardModuloCalculator()
	inputs := generateBenchmarkInputs(100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		input := inputs[i%len(inputs)]
		_, err := calc.CalculateWithTrace(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkAdvancedCalculatorWithTrace benchmarks the advanced implementation with tracing.
func BenchmarkAdvancedCalculatorWithTrace(b *testing.B) {
	calc, err := NewAdvancedModuloCalculator()
	if err != nil {
		b.Fatal(err)
	}
	inputs := generateBenchmarkInputs(100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		input := inputs[i%len(inputs)]
		_, err := calc.CalculateWithTrace(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkInputValidation benchmarks the input validation process.
func BenchmarkInputValidation(b *testing.B) {
	validator := &BinaryStringValidator{}
	inputs := generateBenchmarkInputs(100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		input := inputs[i%len(inputs)]
		err := validator.Validate(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCalculatorsByInputLength benchmarks both implementations across different input lengths.
func BenchmarkCalculatorsByInputLength(b *testing.B) {
	lengths := []int{1, 5, 10, 20, 50, 100}

	for _, length := range lengths {
		b.Run("Standard_Length_"+string(rune(length+'0')), func(b *testing.B) {
			calc := NewStandardModuloCalculator()
			input := generateRandomBinaryForBenchmark(length)

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, err := calc.Calculate(input)
				if err != nil {
					b.Fatal(err)
				}
			}
		})

		b.Run("Advanced_Length_"+string(rune(length+'0')), func(b *testing.B) {
			calc, err := NewAdvancedModuloCalculator()
			if err != nil {
				b.Fatal(err)
			}
			input := generateRandomBinaryForBenchmark(length)

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, err := calc.Calculate(input)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkMemoryAllocation benchmarks memory allocation patterns.
func BenchmarkMemoryAllocation(b *testing.B) {
	b.Run("Standard_Calculator_Creation", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = NewStandardModuloCalculator()
		}
	})

	b.Run("Advanced_Calculator_Creation", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, err := NewAdvancedModuloCalculator()
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Standard_Calculation", func(b *testing.B) {
		calc := NewStandardModuloCalculator()
		input := "1010101010101010"

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := calc.Calculate(input)
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Advanced_Calculation", func(b *testing.B) {
		calc, err := NewAdvancedModuloCalculator()
		if err != nil {
			b.Fatal(err)
		}
		input := "1010101010101010"

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := calc.Calculate(input)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkWorstCaseInputs benchmarks performance on worst-case inputs.
func BenchmarkWorstCaseInputs(b *testing.B) {
	// Worst case: very long strings that exercise all state transitions
	worstCaseInputs := []string{
		strings.Repeat("01", 50),  // Alternating pattern
		strings.Repeat("10", 50),  // Reverse alternating pattern
		strings.Repeat("001", 33), // Pattern that cycles through all states
		strings.Repeat("110", 33), // Another cycling pattern
		strings.Repeat("1", 100),  // All ones
		strings.Repeat("0", 100),  // All zeros
	}

	for i, input := range worstCaseInputs {
		b.Run("Standard_WorstCase_"+string(rune(i+'0')), func(b *testing.B) {
			calc := NewStandardModuloCalculator()

			b.ResetTimer()
			for j := 0; j < b.N; j++ {
				_, err := calc.Calculate(input)
				if err != nil {
					b.Fatal(err)
				}
			}
		})

		b.Run("Advanced_WorstCase_"+string(rune(i+'0')), func(b *testing.B) {
			calc, err := NewAdvancedModuloCalculator()
			if err != nil {
				b.Fatal(err)
			}

			b.ResetTimer()
			for j := 0; j < b.N; j++ {
				_, err := calc.Calculate(input)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkConcurrentAccess benchmarks concurrent access to calculators.
func BenchmarkConcurrentAccess(b *testing.B) {
	b.Run("Standard_Concurrent", func(b *testing.B) {
		calc := NewStandardModuloCalculator()
		inputs := generateBenchmarkInputs(10)

		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				input := inputs[i%len(inputs)]
				_, err := calc.Calculate(input)
				if err != nil {
					b.Fatal(err)
				}
				i++
			}
		})
	})

	b.Run("Advanced_Concurrent", func(b *testing.B) {
		calc, err := NewAdvancedModuloCalculator()
		if err != nil {
			b.Fatal(err)
		}
		inputs := generateBenchmarkInputs(10)

		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				input := inputs[i%len(inputs)]
				_, err := calc.Calculate(input)
				if err != nil {
					b.Fatal(err)
				}
				i++
			}
		})
	})
}

// generateBenchmarkInputs creates a set of diverse inputs for benchmarking.
func generateBenchmarkInputs(count int) []string {
	rand.Seed(time.Now().UnixNano())
	inputs := make([]string, count)

	for i := 0; i < count; i++ {
		length := rand.Intn(50) + 1 // Random length between 1 and 50
		inputs[i] = generateRandomBinaryForBenchmark(length)
	}

	return inputs
}

// generateRandomBinaryForBenchmark creates a random binary string of specified length for benchmarking.
func generateRandomBinaryForBenchmark(length int) string {
	var sb strings.Builder
	sb.Grow(length) // Pre-allocate capacity for better performance

	for i := 0; i < length; i++ {
		if rand.Intn(2) == 0 {
			sb.WriteByte('0')
		} else {
			sb.WriteByte('1')
		}
	}

	return sb.String()
}
