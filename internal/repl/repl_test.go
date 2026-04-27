package repl

import (
	"reflect"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "helloworld",
			expected: []string{"helloworld"},
		},
		{
			input:    "hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  hello  world",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello  world",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "HELLO World",
			expected: []string{"hello", "world"},
		},
	}

	for i, tc := range cases {
		actual := cleanInput(tc.input)
		len_actual := len(actual)
		len_expected := len(tc.expected)
		if len_actual != len_expected {
			t.Errorf("case %d - len %d is not %d", i, len_actual, len_expected)
			continue
		}

		for j := range actual {
			word := actual[j]
			expectedWord := tc.expected[j]
			if !reflect.DeepEqual(word, expectedWord) {
				t.Errorf("case %d - word %d: %s != %s", i, j, word, expectedWord)
			}
		}
	}
}
