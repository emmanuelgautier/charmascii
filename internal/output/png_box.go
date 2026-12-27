package output

import (
	"image"
	"image/draw"
	"math"
)

// Arms of a box-drawing character, from the centre of its cell.
const (
	armLeft = 1 << iota
	armRight
	armUp
	armDown
)

type boxGlyph struct {
	arms    int
	heavy   bool
	rounded bool
	dashed  bool
}

// boxGlyphs are drawn by hand: Go Mono lacks most of them, and drawing the
// whole family keeps corners and edges aligned and continuous.
var boxGlyphs = map[rune]boxGlyph{
	'─': {arms: armLeft | armRight},
	'│': {arms: armUp | armDown},
	'┌': {arms: armRight | armDown},
	'┐': {arms: armLeft | armDown},
	'└': {arms: armRight | armUp},
	'┘': {arms: armLeft | armUp},
	'╭': {arms: armRight | armDown, rounded: true},
	'╮': {arms: armLeft | armDown, rounded: true},
	'╰': {arms: armRight | armUp, rounded: true},
	'╯': {arms: armLeft | armUp, rounded: true},
	'━': {arms: armLeft | armRight, heavy: true},
	'┃': {arms: armUp | armDown, heavy: true},
	'┏': {arms: armRight | armDown, heavy: true},
	'┓': {arms: armLeft | armDown, heavy: true},
	'┗': {arms: armRight | armUp, heavy: true},
	'┛': {arms: armLeft | armUp, heavy: true},
	'┄': {arms: armLeft | armRight, dashed: true},
	'┆': {arms: armUp | armDown, dashed: true},
}

// drawBoxGlyph paints g so that its arms reach the edges of cell.
func drawBoxGlyph(dst draw.Image, cell image.Rectangle, g boxGlyph, src image.Image) {
	t := 1
	if g.heavy {
		t = 3
	}
	// (cx, cy) is the top-left pixel of the stroke crossing.
	cx := cell.Min.X + (cell.Dx()-t)/2
	cy := cell.Min.Y + (cell.Dy()-t)/2

	fill := func(x0, y0, x1, y1 int) {
		draw.Draw(dst, image.Rect(x0, y0, x1, y1), src, image.Point{}, draw.Over)
	}

	// A rounded corner stops its arms short and joins them with a quarter circle.
	r := 0
	if g.rounded {
		r = min(cell.Dx(), cell.Dy()) / 2
	}

	if g.dashed {
		const dashes = 3
		horizontal := g.arms&armLeft != 0
		start, length := cell.Min.Y, cell.Dy()
		if horizontal {
			start, length = cell.Min.X, cell.Dx()
		}
		for i := range dashes {
			from := start + i*length/dashes
			to := max(from+1, start+(i+1)*length/dashes-1)
			if horizontal {
				fill(from, cy, to, cy+t)
			} else {
				fill(cx, from, cx+t, to)
			}
		}
		return
	}

	if g.arms&armLeft != 0 {
		fill(cell.Min.X, cy, cx+t-r, cy+t)
	}
	if g.arms&armRight != 0 {
		fill(cx+r, cy, cell.Max.X, cy+t)
	}
	if g.arms&armUp != 0 {
		fill(cx, cell.Min.Y, cx+t, cy+t-r)
	}
	if g.arms&armDown != 0 {
		fill(cx, cy+r, cx+t, cell.Max.Y)
	}

	if r == 0 {
		return
	}
	dx, dy := 1, 1
	if g.arms&armLeft != 0 {
		dx = -1
	}
	if g.arms&armUp != 0 {
		dy = -1
	}
	steps := r * 4
	for i := range steps + 1 {
		a := float64(i) / float64(steps) * math.Pi / 2
		x := cx + dx*r - dx*int(math.Round(float64(r)*math.Sin(a)))
		y := cy + dy*r - dy*int(math.Round(float64(r)*math.Cos(a)))
		fill(x, y, x+t, y+t)
	}
}
