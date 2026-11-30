package read

import (
	"os"
	"reflect"
	"testing"
)

func TestReadFileToIntArrayByLine(t *testing.T) {
	// Create a temporary file with test data
	file, err := os.CreateTemp("", "testfile")
	if err != nil {
		t.Fatalf("Failed to create temporary file: %v", err)
	}
	defer os.Remove(file.Name())

	// Write test data to the temporary file
	testData := "1\n2\n3\n4\n5"
	_, err = file.WriteString(testData)
	if err != nil {
		t.Fatalf("Failed to write to temporary file: %v", err)
	}

	content := ReadFileToIntArrayByLine(file.Name())
	expected := []int{1, 2, 3, 4, 5}
	if !reflect.DeepEqual(content, expected) {
		t.Errorf("ReadFileToIntArrayByLine(%s) = %v, want %v", file.Name(), content, expected)
	}
}

func TestReadFileToStrArrayByLine(t *testing.T) {
	// Create a temporary file with test data
	file, err := os.CreateTemp("", "testfile")
	if err != nil {
		t.Fatalf("Failed to create temporary file: %v", err)
	}
	defer os.Remove(file.Name())

	// Write test data to the temporary file
	testData := "hello\nworld\nfoo\nbar\nbaz"
	_, err = file.WriteString(testData)
	if err != nil {
		t.Fatalf("Failed to write to temporary file: %v", err)
	}

	content := ReadFileToStrArrayByLine(file.Name())
	expected := []string{"hello", "world", "foo", "bar", "baz"}
	if !reflect.DeepEqual(content, expected) {
		t.Errorf("ReadFileToStrArrayByLine(%s) = %v, want %v", file.Name(), content, expected)
	}
}
