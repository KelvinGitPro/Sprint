package sprint

func RemoveElementsInRange(arr []float64, from, to int) []float64 {
    // Step 1: Swap if from > to
    if from > to {
        from, to = to, from
    }

    // Step 2: Clamp indices between 0 and len(arr)
    if from < 0 {
        from = 0
    }
    if from > len(arr) {
        from = len(arr)
    }
    if to < 0 {
        to = 0
    }
    if to > len(arr) {
        to = len(arr)
    }

    // Step 3: Return combined slice
    return append(arr[:from], arr[to:]...)
}
