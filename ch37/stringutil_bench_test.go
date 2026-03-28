package stringutil

import "testing"

func BenchmarkIsPalindrome(b *testing.B) {
	s := "A man a plan a canal Panama"
	b.ResetTimer() // Exclude preparation time
	for i := 0; i < b.N; i++ {
		IsPalindrome(s)
	}
}
