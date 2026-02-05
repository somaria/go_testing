package validator

import "testing"

func TestValidateAge(t *testing.T) {
  t.Run("valid age", func(t *testing.T) {
    if err := ValidateAge(25); err != nil {
      t.Errorf("ValidateAge(25) = %v; want nil", err)
    }
  })

  t.Run("zero age", func(t *testing.T) {
    if err := ValidateAge(0); err != nil {
      t.Errorf("ValidateAge(0) = %v; want nil", err)
    }
  })

  t.Run("negative age", func(t *testing.T) {
    if err := ValidateAge(-1); err == nil {
      t.Error("ValidateAge(-1) expected error, got nil")
    }
  })

  t.Run("too old", func(t *testing.T) {
    if err := ValidateAge(200); err == nil {
      t.Error("ValidateAge(200) expected error, got nil")
    }
  })
}

func TestValidateEmail(t *testing.T) {
  t.Run("valid email", func(t *testing.T) {
    if err := ValidateEmail("user@example.com"); err != nil {
      t.Errorf("ValidateEmail valid = %v; want nil", err)
    }
  })

  t.Run("empty email", func(t *testing.T) {
    if err := ValidateEmail(""); err == nil {
      t.Error("ValidateEmail empty expected error")
    }
  })

  t.Run("missing at sign", func(t *testing.T) {
    if err := ValidateEmail("userexample.com"); err == nil {
      t.Error("ValidateEmail missing @ expected error")
    }
  })

  t.Run("missing domain dot", func(t *testing.T) {
    if err := ValidateEmail("user@example"); err == nil {
      t.Error("ValidateEmail missing dot expected error")
    }
  })
}

