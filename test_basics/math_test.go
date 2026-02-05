package math

import "testing"

func TestAdd(t *testing.T) {
  result := Add(2, 3)
  if result != 5 {
    t.Errorf("Add(2, 3) = %d; want 5", result)
  }
}

func TestSubtract(t *testing.T) {
  result := Subtract(10, 4)
  if result != 6 {
    t.Errorf("Subtract(10, 4) = %d; want 6", result)
  }
}

func TestMultiply(t *testing.T) {
  result := Multiply(3, 7)
  if result != 21 {
    t.Errorf("Multiply(3, 7) = %d; want 21", result)
  }
}

func TestDivide(t *testing.T) {
  result, err := Divide(10, 2)
  if err != nil {
    t.Fatalf("Divide(10, 2) returned error: %v", err)
  }
  if result != 5 {
    t.Errorf("Divide(10, 2) = %d; want 5", result)
  }
}

func TestDivideByZero(t *testing.T) {
  _, err := Divide(10, 0)
  if err == nil {
    t.Error("Divide(10, 0) expected error, got nil")
  }
}

