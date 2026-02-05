package stringutil

// Reverse returns a reversed copy of the string
func Reverse(s string) string {
  runes := []rune(s)
  for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
    runes[i], runes[j] = runes[j], runes[i]
  }
  return string(runes)
}

// IsPalindrome checks if a string reads the same forwards and backwards
func IsPalindrome(s string) bool {
  return s == Reverse(s)
}

