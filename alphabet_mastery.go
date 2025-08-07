package sprint

func AlphabetMastery(n int) string {
	if n <= 0 || n > 26 {
		return ""
	}

	alphabet := "abcdefghijklmnopqrstuvwxyz"
	return alphabet[:n]
}
