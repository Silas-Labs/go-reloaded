package main

func hexToDecimal(num string) int {
	result := 0
	//42 (hex) yields 66
	for i := 0; i < len(num); i++ {
		result *= 16
		if num[i] >= '0' && num[i] <= '9' {
			result += int(num[i] - '0')
		} else if num[i] >= 'A' && num[i] <= 'F' {
			digit := num[i] - 'A' + 10
			result += int(digit)
		} else if num[i] >= 'a' && num[i] <= 'f' {
			digit := num[i] - 'a' + 10
			result += int(digit)
		}
	}

	return result
}
