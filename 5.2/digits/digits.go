package digits

func intPow(a, b int) int {
	res := 1
	for i := 0; i < b; i++ {
		res *= a
	}
	return res
}

// Only to positives, most significant at 0
func DigitsToInt(buffer []int) int {
	res := 0
	l := len(buffer)
	for i := 0; i < l; i++ {
		res += (buffer[i] * intPow(10, (l-1-i)))
	}
	return res
}

// Only positives to array, most significant at 0
func IntToDigits(value int) []int {
	res := []int{}

	for cur := value; cur > 0; cur = cur / 10 {
		digit := cur % 10
		res = append(res, digit)
	}

	l := len(res)
	for i := 0; i < l/2; i++ {
		t := res[i]
		res[i] = res[l-1-i]
		res[l-1-i] = t
	}

	return res
}
