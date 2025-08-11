package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {
    // Step 1: Swap if from > to
    if from > to {
        from, to = to, from
    }

    // Step 2: Clamp values to valid range
    if from < 0 {
        from = 0
    }
    if to > len(arr) {
        to = len(arr)
    }
    if to < 0 {
        to = 0
    }
    if from > len(arr) {
        from = len(arr)
    }

    // Step 3: Combine slices
    result := append(arr[:from], arr[to:]...)
    return result
}
