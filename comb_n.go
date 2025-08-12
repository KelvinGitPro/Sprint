package sprint

func CombN(n int) []string {
    var result []string

    var backtrack func(start int, current []rune)
    backtrack = func(start int, current []rune) {
        if len(current) == n {
            result = append(result, string(current))
            return
        }
        for digit := start; digit <= 9; digit++ {
            backtrack(digit+1, append(current, rune('0'+digit)))
        }
    }

    backtrack(0, []rune{})
    return result
}
