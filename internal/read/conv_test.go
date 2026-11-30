package read

import (
	"reflect"
	"testing"
)

func TestConvStrToCharArray(t *testing.T) {
	testData := "hello"
	expected := []string{"h", "e", "l", "l", "o"}
	result := ConvStrToCharArray(testData)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("ConvStrToCharArray(%s) = %v, want %v", testData, result, expected)
	}
}

func TestConvIntArrayToStr(t *testing.T) {
	testData := []int{1, 2, 3, 4, 5}
	expected := "12345"
	result := ConvIntArrayToStr(testData)
	if result != expected {
		t.Errorf("ConvIntArrayToStr(%v) = %s, want %s", testData, result, expected)
	}
}

func TestConvStringArrayToIntArray(t *testing.T) {
	testData := []string{"1", "2", "3", "4", "5"}
	expected := []int{1, 2, 3, 4, 5}
	result := ConvStringArrayToIntArray(testData)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("ConvStringArrayToIntArray(%v) = %v, want %v", testData, result, expected)
	}
}

func TestConvIntToIntArray(t *testing.T) {
	testData := 12345
	expected := []int{1, 2, 3, 4, 5}
	result := ConvIntToIntArray(testData)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("ConvIntToIntArray(%d) = %v, want %v", testData, result, expected)
	}
}

func TestConvStrToWordArray(t *testing.T) {
	testData := "hello world foo bar baz"
	expected := []string{"hello", "world", "foo", "bar", "baz"}
	result := ConvStrToWordArray(testData)
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("ConvStrToWordArray(%s) = %v, want %v", testData, result, expected)
	}
}
