package sprint

func GetFirstRune(s string) rune {
    // Convert string to runes to handle Unicode characters correctly
    runes := []rune(s)
    return runes[0]
}
 
