package validator

import (
  "errors"
  "strings"
)

// ValidateAge checks if an age is valid
func ValidateAge(age int) error {
  if age < 0 {
    return errors.New("age cannot be negative")
  }
  if age > 150 {
    return errors.New("age is unrealistically high")
  }
  return nil
}

// ValidateEmail checks if an email address is valid
func ValidateEmail(email string) error {
  if email == "" {
    return errors.New("email cannot be empty")
  }
  if !strings.Contains(email, "@") {
    return errors.New("email must contain @")
  }
  parts := strings.Split(email, "@")
  if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
    return errors.New("email format is invalid")
  }
  if !strings.Contains(parts[1], ".") {
    return errors.New("email domain must contain a dot")
  }
  return nil
}

