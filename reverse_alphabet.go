ppackage sprint

func ReverseAlphabet(step int) string {
	if step <= 0 {
		step = 1
	}

	result := ""
	for ch := 'z'; ch >= 'a'; ch -= rune(step) {
		result += string(ch)
	}

	return result
}