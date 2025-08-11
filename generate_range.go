package sprint

func GenerateRange(min, max int) []int {
    // If range is invalid, return nil
    if min >= max {
        return nil
    }

    // Calculate how many numbers we need
    size := max - min

    // Create slice with that size
    result := make([]int, size)

    // Fill the slice
    for i := 0; i < size; i++ {
        result[i] = min + i
    }

    return result
}
