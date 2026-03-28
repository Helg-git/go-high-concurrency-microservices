package stringutil

import "testing"

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"simple palindrome", "racecar", true},
		{"empty string", "", true},
		{"not palindrome", "hello", false},
		{"palindrome with spaces", "A man a plan a canal Panama", true},
		{"single character", "a", true},
		{"number palindrome", "12321", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsPalindrome(tt.input)
			if got != tt.want {
				t.Errorf("IsPalindrome(%q) = %v, want %v",
					tt.input, got, tt.want)
			}
		})
	}
}

func TestIsPalindromeParallel(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"simple palindrome", "racecar", true},
		{"empty string", "", true},
		{"not palindrome", "hello", false},
		{"palindrome with spaces", "A man a plan a canal Panama", true},
	}

	for _, tt := range tests {
		tt := tt // Capture loop variable (pre Go 1.22)
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // Declare this sub-test can run in parallel
			got := IsPalindrome(tt.input)
			if got != tt.want {
				t.Errorf("IsPalindrome(%q) = %v, want %v",
					tt.input, got, tt.want)
			}
		})
	}
}
