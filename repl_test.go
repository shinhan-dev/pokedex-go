package main

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	tests := []struct{
		input string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range tests {
		actual := cleanInput(c.input)
		expected := c.expected

		if len(actual) != len(expected) {
			t.Errorf("length does not match")
		}

		if !reflect.DeepEqual(expected, actual){
			t.Errorf("\nExpect: %s\nActaul: %v\n", expected, actual)
		}

	}
}