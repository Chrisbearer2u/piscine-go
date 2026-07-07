package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	isNegative := nbr < 0
	if isNegative {
		z01.PrintRune('-')
	}

	var unsignedNbr uint64
	if isNegative {
		if nbr == -9223372036854775808 {
			unsignedNbr = 9223372036854775808
		} else {
			unsignedNbr = uint64(-nbr)
		}
	} else {
		unsignedNbr = uint64(nbr)
	}

	baseLen := len(base)
	digits := []rune{}

	for unsignedNbr > 0 {
		remainder := unsignedNbr % uint64(baseLen)
		digits = append(digits, rune(base[remainder]))
		unsignedNbr /= uint64(baseLen)
	}

	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
}

func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}

	seen := make(map[rune]bool)
	for _, c := range base {
		if c == '+' || c == '-' || seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}
