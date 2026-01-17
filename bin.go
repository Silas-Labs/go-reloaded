package main

func binaryToDecimal(num string) int {
	result := 0

	for _, v := range num {
		result *= 2

		result += int(v - '0')
	}
	return result
}
