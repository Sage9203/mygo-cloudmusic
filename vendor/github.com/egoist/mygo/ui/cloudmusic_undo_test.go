package ui

import "testing"

// Undo skips the empty history entry left by a cancelled IME composition.
func TestUndoSkipsCancelledCompositionStep(t *testing.T) {
	ed := &editor{}
	ed.buf.set("你!")
	ed.undo = []undoStep{
		{changes: []change{{at: 1, inserted: "!"}}},
		{changes: []change{{at: 2}}},
	}
	if !ed.canTakeBack(false) {
		t.Fatal("undo disabled with an earlier edit")
	}
	ed.takeBack(false)
	if ed.buf.s != "你" || ed.canTakeBack(false) {
		t.Fatalf("after undo: text %q, undo enabled %v", ed.buf.s, ed.canTakeBack(false))
	}
	ed.takeBack(true)
	if ed.buf.s != "你!" {
		t.Fatalf("after redo: %q", ed.buf.s)
	}
}
