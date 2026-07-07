package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	for i := 0; i < len(args)-1; i++ {
		for j := 0; j < len(args)-i-1; j++ {
			if compare(args[j], args[j+1]) > 0 {
				args[j], args[j+1] = args[j+1], args[j]
			}
		}
	}

	for _, arg := range args {
		for _, r := range arg {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}

func compare(s1, s2 string) int {
	for i := 0; i < len(s1) && i < len(s2); i++ {
		if s1[i] != s2[i] {
			if s1[i] > s2[i] {
				return 1
			}
			return -1
		}
	}
	if len(s1) > len(s2) {
		return 1
	} else if len(s1) < len(s2) {
		return -1
	}
	return 0
}
