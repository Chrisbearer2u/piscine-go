package piscine

func Capitalize(s string) string {
	s = ToLowerinline(s)
	result := []rune(s)
	newWord := true

	for i, c := range result {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			if newWord && c >= 'a' && c <= 'z' {
				result[i] = c - ('a' - 'A')
			}
			newWord = false
		} else {
			newWord = true
		}
	}
	return string(result)
}

func ToLowerinline(s string) string {
	result := ""

	for _, c := range s {
		if c >= 'A' && c <= 'Z' {
			result += string(c + ('a' - 'A'))
		} else {
			result += string(c)
		}
	}
	return result
}
