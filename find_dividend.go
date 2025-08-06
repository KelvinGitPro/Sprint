package sprint

func FindDividend(from, to, divisor int) int {
	if divisor == 0 {
		return -1 // avoid divide-by-zero panic
	}

	for i := from; i < to; i++ {
		if i%divisor == 0 {
			return i
		}
	}
	return -1
}
