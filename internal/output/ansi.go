package output

import (
	"image/color"
	"strconv"
	"strings"
)

// ansiSpan is a run of text sharing one foreground color.
type ansiSpan struct {
	text string
	fg   color.RGBA
}

// ansiBasicColors maps SGR foreground codes to the color names of parseRGBA.
var ansiBasicColors = map[int]string{
	30: "black", 31: "red", 32: "green", 33: "yellow", 34: "blue", 35: "magenta", 36: "cyan", 37: "white",
	90: "black", 91: "red", 92: "green", 93: "yellow", 94: "blue", 95: "magenta", 96: "cyan", 97: "white",
}

// ansiSpans splits a line on its ANSI escape sequences, applying SGR
// foreground colors. Text without a color uses def.
func ansiSpans(line string, def color.RGBA) []ansiSpan {
	var spans []ansiSpan
	fg := def
	for {
		start := strings.Index(line, "\x1b[")
		if start < 0 {
			break
		}
		if start > 0 {
			spans = append(spans, ansiSpan{line[:start], fg})
		}
		line = line[start+2:]
		end := strings.IndexFunc(line, func(r rune) bool { return r >= 0x40 && r <= 0x7e })
		if end < 0 {
			return spans
		}
		if line[end] == 'm' {
			fg = applySGR(line[:end], fg, def)
		}
		line = line[end+1:]
	}
	if line != "" {
		spans = append(spans, ansiSpan{line, fg})
	}
	return spans
}

// applySGR returns the foreground color after the SGR parameters are applied.
func applySGR(params string, fg, def color.RGBA) color.RGBA {
	fields := strings.Split(params, ";")
	codes := make([]int, len(fields))
	for i, f := range fields {
		codes[i], _ = strconv.Atoi(f) // an empty parameter means 0 (reset)
	}
	for i := 0; i < len(codes); i++ {
		switch c := codes[i]; {
		case c == 0 || c == 39:
			fg = def
		case c == 38 && i+4 < len(codes) && codes[i+1] == 2:
			fg = color.RGBA{uint8(codes[i+2]), uint8(codes[i+3]), uint8(codes[i+4]), 255}
			i += 4
		case ansiBasicColors[c] != "":
			fg = parseRGBA(ansiBasicColors[c], def)
		}
	}
	return fg
}
