package sprint

func ConvertAnyToAny(nbr, baseFrom, baseTo string) string {
	// validate base
	check := func(base string) bool {
		if len(base) < 2 { return false }
		seen := make(map[rune]bool)
		for _, r := range base {
			if r == '+' || r == '-' || seen[r] { return false }
			seen[r] = true
		}
		return true
	}
	if !check(baseFrom) || !check(baseTo) { return "NV" }

	// convert baseFrom → decimal
	toDec := func(s, base string) int {
		val := 0
		b := len(base)
		for _, r := range s {
			idx := -1
			for i, br := range base {
				if r == br { idx = i; break }
			}
			if idx == -1 { return 0 }
			val = val*b + idx
		}
		return val
	}
	dec := toDec(nbr, baseFrom)

	// convert decimal → baseTo
	if dec == 0 { return string(baseTo[0]) }
	out := ""
	b := len(baseTo)
	for dec > 0 {
		out = string(baseTo[dec%b]) + out
		dec /= b
	}
	return out
}
