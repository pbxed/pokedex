package main

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	testCases := []struct {
		description string
		input       string
		expected    []string
	}{
		{
			"Should deal with whitespace",
			" Hello    world",
			[]string{"hello", "world"},
		},
		{
			"Should deal with capitalisation",
			"Charmander Bulbasaur PIKACHU",
			[]string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for _, test := range testCases {
		t.Run(test.description, func(t *testing.T) {
			actual := cleanInput(test.input)

			if len(actual) != len(test.expected) {
				t.Errorf("got slice length %v but want %v", len(actual), len(test.expected))
			}

			if !reflect.DeepEqual(actual, test.expected) {
				t.Errorf("got %v but want %v", actual, test.expected)
			}

			for i := range actual {
				word := actual[i]
				expectedWord := test.expected[i]

				if word != expectedWord {
					t.Errorf("got %v but want %v", word, expectedWord)
				}
			}
		})
	}
}
