package stringutils

import (
	"strings"
)

func Reverse(s string) string {
	result := ""
	for i := len(s) - 1; i >= 0; i-- {
		result += string(s[i])
	}
	return result
}

func ToUpperrr(s string) string {
	return strings.ToUpper(s)
}

func CountWord(s string) int {
	return len(strings.Fields(s))
}

func IsPalindrome(s string) bool {
	for i := 0; i < len(s)/2; i++ {
		if s[i] != s[len(s)-1-i] {
			return false
		}
	}
	return true
}
