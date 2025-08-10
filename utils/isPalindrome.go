package utils

import "unicode"

func IsPalindrome(word string) bool {
	chars := make([]rune, 0, len(word))
	for _, r := range word {
		chars = append(chars, unicode.ToLower(r))
	}
	for i := range len(chars) / 2 {
		if chars[i] != chars[len(chars)-i-1] {
			return false
		}
	}
	return true
}
