package calculator

import "math"

// Calculator performs arithmetic with stored state
type Calculator struct {
  Result float64
}

// New creates a new Calculator
func New() *Calculator {
  return &Calculator{Result: 0}
}

// Add adds n to the result
func (c *Calculator) Add(n float64) {
  c.Result += n
}

// Subtract subtracts n from the result
func (c *Calculator) Subtract(n float64) {
  c.Result -= n
}

// Multiply multiplies the result by n
func (c *Calculator) Multiply(n float64) {
  c.Result *= n
}

// Reset sets the result to zero
func (c *Calculator) Reset() {
  c.Result = 0
}

// Sqrt returns the square root of the result
func (c *Calculator) Sqrt() float64 {
  return math.Sqrt(c.Result)
}

