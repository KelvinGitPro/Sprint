package sprint

func SubstrIndex(s string, toFind string) int {
    n, m := len(s), len(toFind)
    if m == 0 {
        return 0 // empty string is found at start
    }
    for i := 0; i <= n-m; i++ {
        if s[i:i+m] == toFind {
            return i
        }
    }
    return -1
}
