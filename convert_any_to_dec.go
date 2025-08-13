package sprint

func ConvertAnyToDec(s string, base string) int {
	// Validate base
	used := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || used[r] {
			return 0
		}
		used[r] = true
	}
	if len(base) < 2 {
		return 0
	}

	val := 0
	b := len(base)
	for _, r := range s {
		idx := -1
		for i, br := range base {
			if r == br {
				idx = i
				break
			}
		}
		if idx == -1 {
			return 0 // character not in base
		}
		val = val*b + idx
	}
	return val
}
