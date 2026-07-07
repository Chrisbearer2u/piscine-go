package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 || contains(args, "--help") || contains(args, "-h") {
		printHelp()
		return
	}

	insertStr := ""
	orderFlag := false
	mainStr := ""

	for _, arg := range args {
		if hasPrefix(arg, "--insert=") {
			insertStr = arg[len("--insert="):]
		} else if hasPrefix(arg, "-i=") {
			insertStr = arg[len("-i="):]
		} else if arg == "--order" || arg == "-o" {
			orderFlag = true
		} else {
			mainStr = arg
		}
	}

	// Combine the strings
	result := mainStr + insertStr

	// Sort if --order is set
	if orderFlag {
		result = sortString(result)
	}

	// Print result using z01
	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}

// contains manually checks if a slice has a given string
func contains(slice []string, val string) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}

// hasPrefix manually checks if a string starts with a given prefix
func hasPrefix(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if s[i] != prefix[i] {
			return false
		}
	}
	return true
}

// sortString manually sorts a string in ASCII order
func sortString(s string) string {
	runes := []rune(s)
	for i := 0; i < len(runes)-1; i++ {
		for j := 0; j < len(runes)-i-1; j++ {
			if runes[j] > runes[j+1] {
				runes[j], runes[j+1] = runes[j+1], runes[j]
			}
		}
	}
	return string(runes)
}
