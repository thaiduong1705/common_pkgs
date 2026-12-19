package logger

import (
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestSetLogLevel(t *testing.T) {
	t.Cleanup(func() { zerolog.SetGlobalLevel(zerolog.InfoLevel) })

	testcases := []struct {
		name     string
		level    string
		expected zerolog.Level
	}{
		{name: "debug", level: "debug", expected: zerolog.DebugLevel},
		{name: "error", level: "error", expected: zerolog.ErrorLevel},
		{name: "uppercase", level: "WARN", expected: zerolog.WarnLevel},
		{name: "empty falls back to info", level: "", expected: zerolog.InfoLevel},
		{name: "invalid falls back to info", level: "nope", expected: zerolog.InfoLevel},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			SetLogLevel(tc.level)
			assert.Equal(t, tc.expected, zerolog.GlobalLevel())
		})
	}
}
