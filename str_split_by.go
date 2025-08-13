package sprint

func StrSplitBy(s, sep string) []string {
    if s == "" { // special case: empty string returns empty slice
        return []string{}
    }
    var result []string
    start := 0
    for i := 0; i <= len(s)-len(sep); {
        if s[i:i+len(sep)] == sep {
            result = append(result, s[start:i])
            i += len(sep)
            start = i
        } else {
            i++
        }
    }
    result = append(result, s[start:])
    return result
}
