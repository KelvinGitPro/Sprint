package sprint

func NbrBase(n int, base string) string {
	// Validate base
	used := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || used[r] {
			return "NV"
		}
		used[r] = true
	}
	if len(base) < 2 {
		return "NV"
	}

	// Handle zero
	if n == 0 {
		return string(base[0])
	}

	neg := n < 0
	if neg {
		n = -n
	}

	res := ""
	b := len(base)
	for n > 0 {
		res = string(base[n%b]) + res
		n /= b
	}

	if neg {
		res = "-" + res
	}
	return res
}
