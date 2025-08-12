package sprint

import "unicode/utf8"

func StrLength(s string) []int {
    runeCount := utf8.RuneCountInString(s) // Number of characters
    byteCount := len(s)                    // Number of bytes
    return []int{runeCount, byteCount}
}
