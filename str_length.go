package sprint

func StrLength(s string) []int {
    runeCount := 0
    for range s { // loops once per rune, even for multi-byte characters
        runeCount++
    }
    byteCount := len(s) // counts raw bytes
    return []int{runeCount, byteCount}
}

