package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	// Join all arguments into one string separated by spaces
	input := join(args, ' ')

	// Collect all vowels (both lowercase and uppercase)
	vowels := []rune{}
	for _, r := range input {
		if isVowel(r) {
			vowels = append(vowels, r)
		}
	}

	// If no vowels, just print as is
	if len(vowels) == 0 {
		for _, r := range input {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
		return
	}

	// Reverse vowels
	for i, j := 0, len(vowels)-1; i < j; i, j = i+1, j-1 {
		vowels[i], vowels[j] = vowels[j], vowels[i]
	}

	// Replace vowels in order
	vowelIndex := 0
	for _, r := range input {
		if isVowel(r) {
			z01.PrintRune(vowels[vowelIndex])
			vowelIndex++
		} else {
			z01.PrintRune(r)
		}
	}
	z01.PrintRune('\n')
}

// isVowel checks if a rune is a vowel (case-insensitive)
func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

// join joins string slices with a given separator rune
func join(strs []string, sep rune) string {
	result := ""
	for i, s := range strs {
		result += s
		if i < len(strs)-1 {
			result += string(sep)
		}
	}
	return result
}
