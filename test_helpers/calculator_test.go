package calculator

import (
  "fmt"
  "os"
  "testing"
)

// assertResult is a test helper for checking calculator results
func assertResult(t *testing.T, c *Calculator, expected float64) {
  t.Helper()
  if c.Result != expected {
    t.Errorf("got %.2f, want %.2f", c.Result, expected)
  }
}

// newCalcWith creates a calculator with an initial value
func newCalcWith(t *testing.T, initial float64) *Calculator {
  t.Helper()
  c := New()
  c.Add(initial)
  return c
}

func TestMain(m *testing.M) {
  fmt.Println("Setting up test suite...")
  code := m.Run()
  fmt.Println("Cleaning up test suite...")
  os.Exit(code)
}

func TestAdd(t *testing.T) {
  c := New()
  c.Add(5)
  assertResult(t, c, 5)

  c.Add(3)
  assertResult(t, c, 8)
}

func TestSubtract(t *testing.T) {
  c := newCalcWith(t, 10)
  c.Subtract(4)
  assertResult(t, c, 6)
}

func TestMultiply(t *testing.T) {
  c := newCalcWith(t, 3)
  c.Multiply(7)
  assertResult(t, c, 21)
}

func TestReset(t *testing.T) {
  c := newCalcWith(t, 42)
  c.Reset()
  assertResult(t, c, 0)
}

func TestSqrt(t *testing.T) {
  c := newCalcWith(t, 16)
  got := c.Sqrt()
  if got != 4 {
    t.Errorf("Sqrt() = %.2f, want 4.00", got)
  }
}

func TestSkipExample(t *testing.T) {
  t.Skip("skipping: demonstrates t.Skip()")
  t.Error("this should not run")
}

