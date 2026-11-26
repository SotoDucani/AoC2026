package read

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Read a file by line and return an array of integers.
// Panics if the file cannot be read or if any line cannot be converted to an integer.
func ReadFileToIntArrayByLine(filepath string) []int {
	file, err := os.Open(filepath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var intarray []int
	for scanner.Scan() {
		cur, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}
		intarray = append(intarray, cur)
	}

	if scanner.Err() != nil {
		fmt.Println("Error reading file:", scanner.Err())
	}

	return intarray
}

// Read a file by line and return an array of strings.
// Panics if the file cannot be read.
func ReadFileToStrArrayByLine(filepath string) []string {
	file, err := os.Open(filepath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var strarray []string
	for scanner.Scan() {
		cur := scanner.Text()
		strarray = append(strarray, cur)
	}

	if scanner.Err() != nil {
		fmt.Println("Error reading file:", scanner.Err())
	}

	return strarray
}

// Convert a string to an array of characters.
func StrToCharArray(str string) []string {
	runes := []rune(str)
	var chars []string
	for i := range runes {
		chars = append(chars, string(runes[i]))
	}
	return chars
}

// Convert an array of integers to a string.
func IntArrayToStr(intarray []int) string {
	result := ""
	for _, num := range intarray {
		result = result + strconv.Itoa(num)
	}
	return result
}

// Convert an array of strings to an array of integers.
func StringArrayToIntArray(str []string) []int {
	var ints []int
	for i := range str {
		cur, _ := strconv.Atoi(str[i])
		ints = append(ints, cur)
	}
	return ints
}

// Convert an integer to an array of its digits.
func IntToIntArray(number int) []int {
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
func StrToWordArray(str string) []string {
	words := strings.Split(str, " ")
	return words
}
