package stringutil

import "unicode"

// IsPalindrome checks if a string is a palindrome, ignoring spaces and punctuation.
func IsPalindrome(s string) bool {
	runes := []rune{}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			runes = append(runes, unicode.ToLower(r))
		}
	}
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}
