package sprint

func GetLastRune(s string) rune {
    // Convert to runes so multi-byte Unicode characters are handled correctly
    runes := []rune(s)
    return runes[len(runes)-1] // Last element
}
