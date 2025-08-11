package sprint

func StrToInt(s string) int {
    sign := 1
    start := 0
    result := 0

    if len(s) == 0 {
        return 0
    }

    // Check if number is negative
    if s[0] == '-' {
        sign = -1
        start = 1
    } else if s[0] == '+' {
        start = 1
    }

    for i := start; i < len(s); i++ {
        ch := s[i]
        if ch < '0' || ch > '9' {
            return 0 // invalid number → return 0
        }
        result = result*10 + int(ch-'0')
    }

    return sign * result
}
