package sprint

func ConvertAnyToAny(nbr, baseFrom, baseTo string) string {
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

	// baseFrom → decimal
	toDec := func(s, base string) int {
		val := 0
		for _, r := range s {
			idx := -1
			for i := 0; i < len(base); i++ { // strict order, byte by byte
				if r == rune(base[i]) { idx = i; break }
			}
			if idx == -1 { return 0 }
			val = val*len(base) + idx
		}
		return val
	}
	dec := toDec(nbr, baseFrom)

	// decimal → baseTo
	if dec == 0 { return string(baseTo[0]) }
	out := ""
	for dec > 0 {
		out = string(baseTo[dec%len(baseTo)]) + out
		dec /= len(baseTo)
	}
	return out
}
