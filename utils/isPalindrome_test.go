package utils_test

import (
	"fmt"
	"github.com/marcosparreiras/testsgo/utils"
	"testing"
)

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		word string
		want bool
	}{
		{"kaiak", true},
		{"abba", true},
		{"marcos", false},
		{"été", true},
		{"kAiaK", true},
		{"aBbA", true},
	}
	for _, test := range tests {
		if got := utils.IsPalindrome(test.word); got != test.want {
			t.Errorf("IsPalindrome(%q) = %v, want = %v", test.word, got, test.want)
		}
	}
}

func BenchmarkIsPalindrome(b *testing.B) {
	for b.Loop() {
		utils.IsPalindrome("kaiak")
	}
}

func ExampleIsPalindrome() {
	fmt.Println(utils.IsPalindrome("kaiak"))
	fmt.Println(utils.IsPalindrome("marcos"))
	// Output:
	// true
	// false
}
