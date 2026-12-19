package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const randomLength = 7

func TestStringGenerator_Generate(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name   string
		length int
	}{
		{name: "zero length", length: 0},
		{name: "one char", length: 1},
		{name: "normal length", length: 10},
		{name: "long string", length: 100},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			utilStringGen := NewStringGenerator()
			s, err := utilStringGen.Generate(tc.length)

			assert.NoError(t, err)
			assert.Len(t, s, tc.length)
			assert.Regexp(t, "^[a-zA-Z0-9]*$", s)
		})
	}

	t.Run("two calls give different results", func(t *testing.T) {
		t.Parallel()
		utilStringGen := NewStringGenerator()
		a, err := utilStringGen.Generate(randomLength)
		assert.NoError(t, err)
		b, err := utilStringGen.Generate(randomLength)
		assert.NoError(t, err)

		assert.NotEqual(t, a, b)
	})
}

func TestStringGenerator_EncodeBase62(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name     string
		input    uint64
		expected string
	}{
		{name: "zero", input: 0, expected: "0"},
		{name: "single digit", input: 9, expected: "9"},
		{name: "first letter", input: 10, expected: "A"},
		{name: "last single char", input: 61, expected: "z"},
		{name: "first two chars", input: 62, expected: "10"},
		{name: "larger number", input: 3844, expected: "100"},
		{name: "max uint64", input: ^uint64(0), expected: "LygHa16AHYF"},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gen := NewStringGenerator().(*stringGenerator)
			assert.Equal(t, tc.expected, gen.EncodeBase62(tc.input))
		})
	}
}
