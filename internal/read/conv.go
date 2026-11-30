package read

import (
	"strconv"
	"strings"
)

// Convert a string to an array of (still string) characters.
func ConvStrToCharArray(str string) []string {
	runes := []rune(str)
	var chars []string
	for i := range runes {
		chars = append(chars, string(runes[i]))
	}
	return chars
}

// Convert an array of integers to a string.
func ConvIntArrayToStr(intarray []int) string {
	result := ""
	for _, num := range intarray {
		result = result + strconv.Itoa(num)
	}
	return result
}

// Convert an array of strings to an array of integers.
func ConvStringArrayToIntArray(str []string) []int {
	var ints []int
	for i := range str {
		cur, _ := strconv.Atoi(str[i])
		ints = append(ints, cur)
	}
	return ints
}

// Convert an integer to an array of its digits.
func ConvIntToIntArray(number int) []int {
	numstr := strconv.Itoa(number)
	strarray := strings.Split(numstr, "")
	var intarray []int
	for _, i := range strarray {
		j, _ := strconv.Atoi(i)
		intarray = append(intarray, j)
	}
	return intarray
}

// Convert a string to an array of words.
func ConvStrToWordArray(str string) []string {
	words := strings.Split(str, " ")
	return words
}
