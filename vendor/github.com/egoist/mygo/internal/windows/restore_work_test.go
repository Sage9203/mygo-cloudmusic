//go:build windows && (amd64 || arm64)

package windows

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// A saved window used to pass the overlap check even with its title bar off screen.
func TestRestoreWorkArea(t *testing.T) {
	type R = platform.Rect
	main := screenDisplay{bounds: R{Width: 1920, Height: 1080}, work: R{Width: 1920, Height: 1040}, dpi: 96}
	top := screenDisplay{bounds: main.bounds, work: R{Y: 48, Width: 1920, Height: 1032}, dpi: 120}
	upper := screenDisplay{bounds: R{Y: -1080, Width: 1920, Height: 1080}, work: R{Y: -1080, Width: 1920, Height: 1040}, dpi: 144}
	for _, tt := range []struct {
		name        string
		displays    []screenDisplay
		saved, want R
	}{
		{"above", []screenDisplay{main}, R{X: 100, Y: -80, Width: 1280, Height: 800}, R{X: 100, Y: 0, Width: 1280, Height: 800}},
		{"taskbar and scale", []screenDisplay{top}, R{X: 100, Y: 0, Width: 1280, Height: 800}, R{X: 100, Y: 48, Width: 1600, Height: 1000}},
		{"upper display and shrink", []screenDisplay{main, upper}, R{X: 0, Y: -1200, Width: 1920, Height: 1200}, upper.work},
		{"mostly upper", []screenDisplay{main, upper}, R{X: 0, Y: -900, Width: 1920, Height: 1200}, upper.work},
		{"side", []screenDisplay{main}, R{X: -200, Y: 50, Width: 1280, Height: 800}, R{X: -200, Y: 50, Width: 1280, Height: 800}},
		{"disconnected", []screenDisplay{main}, R{X: 2100, Y: 0, Width: 1280, Height: 800}, R{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := restoreStateBounds(tt.saved, platform.Size{Width: 1280, Height: 800}, tt.displays)
			if ok != (tt.want.Width > 0) || got != tt.want {
				t.Fatalf("got %+v, %v, want %+v", got, ok, tt.want)
			}
		})
	}
}
