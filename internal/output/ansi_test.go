package output

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestANSISpans(t *testing.T) {
	def := color.RGBA{1, 2, 3, 255}

	tests := map[string]struct {
		line string
		want []ansiSpan
	}{
		"plain":     {"ab", []ansiSpan{{"ab", def}}},
		"truecolor": {"\x1b[38;2;10;20;30mab\x1b[mcd", []ansiSpan{{"ab", color.RGBA{10, 20, 30, 255}}, {"cd", def}}},
		"basic":     {"\x1b[91mab\x1b[0m", []ansiSpan{{"ab", color.RGBA{255, 0, 0, 255}}}},
		"truncated": {"ab\x1b[38;2", []ansiSpan{{"ab", def}}},
		"empty":     {"", nil},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, ansiSpans(tt.line, def))
		})
	}
}
