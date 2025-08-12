package sprint

func NRune(s string, i int) rune {
    runes := []rune(s)   // Convert to runes so index works with all characters
    return runes[i]    // `i` is 1-based according to your example
}
