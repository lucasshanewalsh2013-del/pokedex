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
		input:    "  hello  world  ",
		expected: []string{"hello", "world"},
	},
	{
		input:	  "1  1",
		expected: []string{"1", "1"},
	},
	{
		input:    "  ",
		expected: []string{},
	},
}
for _, c := range cases {
	actual := cleanInput(c.input)
	if len(actual) != len(c.expected) {
		t.Errorf("expected length %d, got %d. Input: %q, Expected: %v, Actual: %v", 
    	len(c.expected), len(actual), c.input, c.expected, actual)
	}
	for i := range actual {
		word := actual[i]
		expectedWord := c.expected[i]
		if word != expectedWord {
			t.Errorf("wrong word bozo")
	}
}
}
}