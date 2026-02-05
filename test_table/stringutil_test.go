package stringutil

import "testing"

func TestReverse(t *testing.T) {
  tests := []struct {
    name     string
    input    string
    expected string
  }{
    {"simple word", "hello", "olleh"},
    {"empty string", "", ""},
    {"single char", "a", "a"},
    {"palindrome", "racecar", "racecar"},
    {"with spaces", "go lang", "gnal og"},
    {"unicode", "Hello, 世界", "界世 ,olleH"},
  }

  for _, tt := range tests {
    got := Reverse(tt.input)
    if got != tt.expected {
      t.Errorf("Reverse(%q) = %q, want %q",
        tt.input, got, tt.expected)
    }
  }
}

func TestIsPalindrome(t *testing.T) {
  tests := []struct {
    name     string
    input    string
    expected bool
  }{
    {"palindrome word", "racecar", true},
    {"not palindrome", "hello", false},
    {"empty string", "", true},
    {"single char", "a", true},
    {"even palindrome", "abba", true},
  }

  for _, tt := range tests {
    got := IsPalindrome(tt.input)
    if got != tt.expected {
      t.Errorf("IsPalindrome(%q) = %v, want %v",
        tt.input, got, tt.expected)
    }
  }
}

