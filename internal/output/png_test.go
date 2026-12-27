package output_test

import (
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/emmanuelgautier/charmascii/internal/output"
)

func TestWritePNG_Basic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.png")
	err := output.WritePNG(path, []string{"Hello", "World"}, "black", "white", output.Metadata{})
	require.NoError(t, err)

	// Verify it's a valid PNG.
	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close() //nolint:errcheck

	img, err := png.Decode(f)
	require.NoError(t, err)
	bounds := img.Bounds()
	assert.Greater(t, bounds.Dx(), 0)
	assert.Greater(t, bounds.Dy(), 0)
}

func TestWritePNG_MultiLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "multi.png")
	lines := []string{"line1", "line2", "line3", "line4"}
	err := output.WritePNG(path, lines, "black", "cyan", output.Metadata{})
	require.NoError(t, err)

	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close() //nolint:errcheck

	img, err := png.Decode(f)
	require.NoError(t, err)
	// More lines → taller image (rough check: height > width is unlikely for 5-char lines).
	bounds := img.Bounds()
	assert.Greater(t, bounds.Dy(), 0)
}

func TestWritePNG_ANSIStripped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ansi.png")
	// Should not error even with ANSI codes in lines.
	err := output.WritePNG(path, []string{"\x1b[31mred text\x1b[0m"}, "black", "white", output.Metadata{})
	require.NoError(t, err)
}

func TestWritePNG_HexColors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hex.png")
	err := output.WritePNG(path, []string{"test"}, "#1A2B3C", "#FFFFFF", output.Metadata{})
	require.NoError(t, err)

	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close() //nolint:errcheck
	_, err = png.Decode(f)
	require.NoError(t, err)
}

func TestWritePNG_InvalidPath(t *testing.T) {
	err := output.WritePNG("/nonexistent/dir/out.png", []string{"x"}, "black", "white", output.Metadata{})
	assert.Error(t, err)
}

func TestWritePNG_EmptyLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.png")
	err := output.WritePNG(path, []string{}, "black", "white", output.Metadata{})
	require.NoError(t, err)

	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close() //nolint:errcheck

	cfg, err := png.Decode(f)
	require.NoError(t, err)
	// Should produce a 1×1 (minimum) image.
	assert.GreaterOrEqual(t, cfg.Bounds().Dx(), 1)
}

func TestWritePNG_ANSIColors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "colors.png")
	lines := []string{"\x1b[38;2;255;0;0m─\x1b[m", "\x1b[38;2;0;0;255m─\x1b[m"}
	require.NoError(t, output.WritePNG(path, lines, "black", "white", output.Metadata{}))

	colors := pngColors(t, path)
	assert.Contains(t, colors, color.RGBA{255, 0, 0, 255})
	assert.Contains(t, colors, color.RGBA{0, 0, 255, 255})
	assert.NotContains(t, colors, color.RGBA{255, 255, 255, 255})
}

// Corners missing from Go Mono must not all render as the same placeholder.
func TestWritePNG_BoxCorners(t *testing.T) {
	seen := map[string]string{}
	for _, corner := range []string{"╭", "╮", "╰", "╯", "┏", "┓", "┗", "┛", "┄", "┆"} {
		path := filepath.Join(t.TempDir(), "corner.png")
		require.NoError(t, output.WritePNG(path, []string{corner}, "black", "white", output.Metadata{}))

		data, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.NotContains(t, seen, string(data), "%s renders like %s", corner, seen[string(data)])
		seen[string(data)] = corner
	}
}

func pngColors(t *testing.T, path string) map[color.RGBA]bool {
	t.Helper()
	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close() //nolint:errcheck

	img, err := png.Decode(f)
	require.NoError(t, err)

	colors := map[color.RGBA]bool{}
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			colors[color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}] = true
		}
	}
	return colors
}
