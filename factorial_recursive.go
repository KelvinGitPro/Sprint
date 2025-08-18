package sprint

func FactorialRecursive(n int) int {
	if n < 0 {
		return 0
	}
	if n == 0 || n == 1 {
		return 1
	}
	sub := FactorialRecursive(n - 1)
	if sub == 0 {
		return 0
	}
	// simple overflow check without risky constants
	if n > 46340 { // sqrt(2^31 -1) ~ max safe multiplication
		return 0
	}
	return n * sub
}


