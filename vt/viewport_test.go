package vt

import (
	"fmt"
	"testing"
)

// A line keeps its name, index plus LinesTrimmed, as the full scrollback
// drops older lines, and a held viewport stays on it.
func TestViewportHoldAndLinesTrimmed(t *testing.T) {
	o := NewOptions()
	o.Cols, o.Rows, o.Scrollback = 20, 4, 10
	term := NewTerminal(o)
	n := 0
	write := func(count int) {
		for range count {
			term.WriteString(fmt.Sprintf("line %d\r\n", n))
			n++
		}
	}
	write(30)
	b := term.Buffer()
	if b.YDisp != b.YBase {
		t.Fatalf("not following: YDisp %d, YBase %d", b.YDisp, b.YBase)
	}
	name, text := b.LinesTrimmed+b.YDisp, line(term, 0)

	term.ViewportHold()
	write(5)
	if got := b.LinesTrimmed + b.YDisp; got != name {
		t.Errorf("the held viewport moved from line %d to %d", name, got)
	}
	if got := b.TranslateBufferLineToString(name-b.LinesTrimmed, true, 0, 20); got != text {
		t.Errorf("line %d was %q, now %q", name, text, got)
	}

	term.ScrollToBottom()
	if term.ViewportHeld() {
		t.Error("still held at the bottom")
	}
	write(1)
	if b.YDisp != b.YBase {
		t.Error("not following after ScrollToBottom")
	}
}
