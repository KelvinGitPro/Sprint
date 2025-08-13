package sprint

func AlphaNumber(n int) string {
	digits := "abcdefghij" // 0→a ... 9→j
	out := ""
	if n < 0 {
		out = "-"
		n = -n
	}
	if n == 0 {
		return string(digits[0])
	}
	num := ""
	for n > 0 {
		num = string(digits[n%10]) + num
		n /= 10
	}
	return out + num
}
