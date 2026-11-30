package read

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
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
