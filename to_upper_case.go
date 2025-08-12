package sprint

func ToUpperCase(s string) string {
    result := ""
    for _, r := range s {
        if r >= 'a' && r <= 'z' {
            r -= 'a' - 'A'
        }
        result += string(r)
    }
    return result
}
