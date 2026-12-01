package ui

import (
	"testing"
	"time"
)

// A completed exit releases its temporary layers even if its former frame is still referenced.
func TestExitTransitionDropsRetainedLayers(t *testing.T) {
	show := true
	tt := NewTester(func(c *Context) {
		if !show {
			return
		}
		Box(c.Key("page")).Transition(ElementTransition{Exit: &Motion{}, Duration: 100 * time.Millisecond}).
			Background(RGB(255, 255, 255)).Children(func() {
			for i := range 5 {
				Row(c.Key(i)).Padding(6, 12).Radius(12).Opacity(0.5).Background(RGB(251, 235, 225)).Children(func() {
					Text(c, "the quick brown fox jumps over the lazy dog")
				})
			}
		})
	}, 200, 150)
	defer tt.rt.close()
	show = false
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	var layers []*node
	var collect func(*node)
	collect = func(n *node) {
		if n.st.effectLayer != nil {
			layers = append(layers, n)
		}
		for child := n.first; child != nil; child = child.next {
			collect(child)
		}
	}
	for _, r := range tt.rt.trans {
		if r.ghost != nil {
			collect(r.ghost)
		}
	}
	if len(layers) == 0 {
		t.Fatal("the exiting element painted no temporary layers")
	}
	tt.Advance(250 * time.Millisecond)
	for _, n := range layers {
		if n.st.effectLayer != nil {
			t.Error("a completed exit still owns a temporary layer")
		}
	}
}
