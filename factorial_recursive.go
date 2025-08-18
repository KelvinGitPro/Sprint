package sprint

// import "fmt"

func FactorialRecursive(n int) int {
	// negative numbers not allowed
	if n < 0 {
		return 0
	}
	// base case
	if n == 0 || n == 1 {
		return 1
	}

	// recursive call
	sub := FactorialRecursive(n - 1)

	// if recursion already failed (overflow)
	if sub == 0 {
		return 0
	}

	// check overflow safely using 32-bit max int (2147483647)
	if n > 0 && sub > 2147483647/n {
		return 0
	}

	return n * sub
}

//func main() {
	fmt.Println(FactorialRecursive(5))   // 120
	fmt.Println(FactorialRecursive(-3))  // 0
	fmt.Println(FactorialRecursive(13))  // 0 (overflow for 32-bit int)
//}


//import "fmt"

// func FactorialRecursive(n int) int {
	if n < 0 {
		return 0
	}
	if n == 0 || n == 1 {
		return 1
	}
	
	// recursive step
	sub := FactorialRecursive(n - 1)
	
	// if overflow happened in deeper calls
	if sub == 0 {
		return 0
	}

	// check overflow before multiplying
	if sub > (1<<31-1)/n {
		return 0
	}
	return n * sub
// }

//func main() {
//	fmt.Println(FactorialRecursive(5))   // 120
//	fmt.Println(FactorialRecursive(-3))  // 0
//	fmt.Println(FactorialRecursive(13))  // 0 (overflow for 32-bit int)
//}
