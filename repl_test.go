package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world    ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "some other thing",
			expected: []string{"some", "other", "thing"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("lengths don't match %v vs %v", actual, c.expected)
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Fatalf("%s does not match expected %s", word, expectedWord)
			}
		}
	}
}
