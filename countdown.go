package sprint

func Countdown(n int) string {
	result := ""

	for i := n; i > 0; i -= 2 {
		result += itoa(i) + ", "
	}

	result += "0!"
	return result
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	if i == 1 {
		return "1"
	}
	if i == 2 {
		return "2"
	}
	if i == 3 {
		return "3"
	}
	if i == 4 {
		return "4"
	}
	if i == 5 {
		return "5"
	}
	if i == 6 {
		return "6"
	}
	if i == 7 {
		return "7"
	}
	if i == 8 {
		return "8"
	}
	if i == 9 {
		return "9"
	}
	return ""
}
