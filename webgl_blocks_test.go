package xterm

import (
	"math/rand"
	"testing"

	"github.com/0magnet/xterm-go/vt"
)

func area(rs []blockRect) int {
	n := 0
	for _, r := range rs {
		n += int(r.x1-r.x0) * int(r.y1-r.y0)
	}
	return n
}

func TestBlockRectsCoverTheirShape(t *testing.T) {
	want := map[uint32]int{ // area in 64ths of a cell
		0x2580: 32, 0x2581: 8, 0x2584: 32, 0x2587: 56, 0x2588: 64,
		0x2589: 56, 0x258C: 32, 0x258F: 8, 0x2590: 32, 0x2594: 8, 0x2595: 8,
		0x2596: 16, 0x2597: 16, 0x2598: 16, 0x2599: 48, 0x259A: 32,
		0x259B: 48, 0x259C: 48, 0x259D: 16, 0x259E: 32, 0x259F: 48,
	}
	for code, a := range want {
		var out [2]blockRect
		n := blockRects(code, &out)
		if got := area(out[:n]); got != a {
			t.Errorf("U+%04X covers %d, want %d", code, got, a)
		}
	}
	for _, code := range []uint32{0x2591, 0x2592, 0x2593, 'A', ' ', 0x2800} {
		var out [2]blockRect
		if blockRects(code, &out) != 0 {
			t.Errorf("U+%04X should stay in the atlas", code)
		}
	}
}

func TestBlockEdgesMeetWithoutGaps(t *testing.T) {
	for _, size := range []int{7, 9, 17, 18} {
		if blockEdge(size, 0) != 0 || blockEdge(size, blockUnits) != size {
			t.Errorf("size %d: edges do not span the cell", size)
		}
		if blockEdge(size, 4) <= 0 || blockEdge(size, 4) >= size {
			t.Errorf("size %d: half is outside the cell", size)
		}
	}
}

func TestBlocksWithExtraDrawingStayInTheAtlas(t *testing.T) {
	if !blockPainted(0x2580, 0, 0) {
		t.Error("a plain half block is drawn as a rectangle")
	}
	if blockPainted(0x2580, vt.FgUnderline, 0) || blockPainted(0x2580, vt.FgStrikethrough, 0) ||
		blockPainted(0x2580, vt.FgInvisible, 0) || blockPainted(0x2580, 0, vt.BgDim) {
		t.Error("a block that is lined, hidden or dimmed needs its glyph")
	}
	if blockPainted(0x2580|combinedCharBitMask, 0, 0) {
		t.Error("a combined character is not a block")
	}
}

func TestBlockColor(t *testing.T) {
	colors := NewColorSet(vt.Theme{})
	rgb := func(r, g, b uint32) uint32 { return vt.AttrCMRGB | r<<16 | g<<8 | b }
	if got := blockColor(rgb(1, 2, 3), rgb(9, 9, 9), colors); got != 0x010203 {
		t.Errorf("rgb foreground = %06x", got)
	}
	if got := blockColor(rgb(1, 2, 3)|vt.FgInverse, rgb(9, 8, 7), colors); got != 0x090807 {
		t.Errorf("inverse takes the background, got %06x", got)
	}
	if got, want := blockColor(vt.AttrCMP16|1|vt.FgBold, 0, colors), cssToRGB(colors.Ansi[9]); got != want {
		t.Errorf("bold red is bright red, got %06x want %06x", got, want)
	}
	if got, want := blockColor(0, 0, colors), cssToRGB(colors.Foreground); got != want {
		t.Errorf("default foreground, got %06x want %06x", got, want)
	}
}

// A picture in half blocks with a color of its own at every cell, as plasma
// draws, asks the atlas for a new glyph per cell per frame. This counts the
// glyphs the atlas is asked for, with and without the blocks drawn as
// rectangles.
func TestPlasmaLikeFramesAskTheAtlasForNothing(t *testing.T) {
	const cols, rows, frames = 100, 30, 20
	rng := rand.New(rand.NewSource(1)) //nolint:gosec // a repeatable picture, not a secret
	type key struct{ code, bg, fg uint32 }
	before, after := map[key]bool{}, map[key]bool{}
	for f := 0; f < frames; f++ {
		for i := 0; i < cols*rows; i++ {
			k := key{0x2580, vt.AttrCMRGB | rng.Uint32()&vt.AttrRGBMask, vt.AttrCMRGB | rng.Uint32()&vt.AttrRGBMask}
			before[k] = true
			if !blockPainted(k.code, k.fg, k.bg) {
				after[k] = true
			}
		}
	}
	t.Logf("glyphs asked of the atlas over %d frames: %d before, %d after", frames, len(before), len(after))
	if len(before) < frames*cols*rows/2 {
		t.Fatalf("the picture was not varied enough to mean anything: %d", len(before))
	}
	if len(after) != 0 {
		t.Errorf("%d glyphs still reach the atlas", len(after))
	}
}

func TestDirtyRect(t *testing.T) {
	var d dirtyRect
	if all, _, _, w, _ := d.take(); all || w != 0 {
		t.Fatal("a fresh rectangle is clean")
	}
	d.add(10, 20, 5, 6)
	d.add(40, 8, 3, 3)
	all, x, y, w, h := d.take()
	if all || x != 10 || y != 8 || w != 33 || h != 18 {
		t.Errorf("union = all %v %d,%d %dx%d", all, x, y, w, h)
	}
	if _, _, _, w, _ := d.take(); w != 0 {
		t.Error("take did not start over")
	}
	d.add(1, 1, 2, 2)
	d.markAll()
	d.add(5, 5, 1, 1)
	if all, _, _, _, _ := d.take(); !all {
		t.Error("marking all must win over later adds")
	}
	d.add(1, 1, 0, 4)
	if _, _, _, w, _ := d.take(); w != 0 {
		t.Error("an empty add must change nothing")
	}
}
