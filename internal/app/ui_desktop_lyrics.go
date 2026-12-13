package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
)

func (a *app) refreshDesktopLyrics() {
	if w := a.desktopLyricsWin; w != nil {
		w.Invalidate()
	}
}

func (a *app) toggleDesktopLyrics() {
	if w := a.desktopLyricsWin; w != nil {
		w.Close()
		return
	}
	r := mygo.Screen.PrimaryDisplay().WorkArea
	width, height := min(1100, r.Width*9/10), 128
	w := mygo.NewWindow(mygo.WindowOptions{
		Title: "桌面歌词", Frameless: true, Transparent: true, DisableShadow: true,
		DisableResize: true, DisableMaximize: true, SkipTaskbar: true, AlwaysOnTop: true,
		Width: width, Height: height, X: r.X + (r.Width-width)/2, Y: r.Y + r.Height - height - 24,
		Content: ui.View(a.desktopLyricsView),
	})
	a.desktopLyricsWin = w
	w.OnClosed(func() {
		a.desktopLyricsWin = nil
		a.redraw()
	})
}

// Wake at the next timestamp and read the audio clock again, including
// after a seek or pause. Never keep a previous track's text in the window.
func (a *app) desktopLine(pos time.Duration) (lyrics.Line, time.Duration) {
	lines, _ := a.pl.Lyrics()
	i := lyrics.Index(lines, pos)
	var line lyrics.Line
	if i >= 0 {
		line = lines[i]
		if !a.settings.DesktopTranslation {
			line.Translation = ""
		}
		if !desktopTimed(line) {
			line.Words = nil
		}
	}
	if !a.pl.Playing() {
		return line, 0
	}
	var next time.Duration
	if i+1 < len(lines) {
		next = lines[i+1].At - pos
	}
	for _, w := range line.Words {
		if pos >= w.End {
			continue
		}
		wait := min(40*time.Millisecond, w.End-pos)
		if pos < w.Start {
			wait = w.Start - pos
		}
		if next == 0 || wait < next {
			next = wait
		}
		break
	}
	return line, next
}

// LRC lines also have Words, but their times are evenly distributed.
func desktopTimed(line lyrics.Line) bool {
	if !line.Timed || len(line.Words) == 0 {
		return false
	}
	prev := line.At
	for _, w := range line.Words {
		if w.Start < prev || w.End < w.Start || w.End > line.End || w.Text == "" {
			return false
		}
		// A punctuation mark may share the next word's onset without
		// taking any time. The parser can attach spaces to it.
		if w.End == w.Start && (strings.TrimSpace(w.Text) == "" || strings.TrimFunc(w.Text, isMark) != "") {
			return false
		}
		prev = w.Start
	}
	return true
}

func desktopSubtitle(c *ui.Context, line lyrics.Line, pos time.Duration) {
	width, height := c.Size()
	room := width - 40
	size := float32(32)
	for size > 12 {
		_, h := c.MeasureText(room, ui.Span{Text: line.Text, Size: size, Weight: 600})
		if line.Translation != "" {
			_, sub := c.MeasureText(room, ui.Span{Text: line.Translation, Size: size * 0.72, Weight: 500})
			h += sub + 2
		}
		if h <= height-36 {
			break
		}
		size -= 2
	}
	ui.Column(c).AlignItems(ui.Center).MaxWidth(width-16).Padding(4, 12).Gap(2).Radius(8).
		Background(ui.RGBA(0, 0, 0, 0.3)).Children(func() {
		style := func(e ui.Element) ui.Element {
			return e.MaxWidth(room).TextAlign(ui.Center).TextShadow(0, 1, 3, ui.RGBA(0, 0, 0, 0.7))
		}
		if len(line.Words) > 0 {
			style(ui.RichText(c.Key("words"))).FontSize(size).FontWeight(600).Children(func() {
				lightWords(c, line.Words, pos, 0, 0.70)
			})
		} else {
			style(ui.Text(c, line.Text)).FontSize(size).FontWeight(600).TextColor(white)
		}
		if line.Translation != "" {
			style(ui.Text(c, line.Translation)).FontSize(size * 0.72).FontWeight(500).TextColor(white.Alpha(0.88))
		}
	})
}

func (a *app) desktopLyricsView(c *ui.Context) {
	c.Root().Background(ui.Transparent)
	pos := a.pl.Position()
	line, next := a.desktopLine(pos)
	if next > 0 {
		c.After(next)
	}
	root := ui.Box(c).Fill().Center().DragWindow()
	root.Children(func() {
		if line.Text != "" {
			desktopSubtitle(c, line, pos)
		}
		w := a.desktopLyricsWin
		if w == nil || !root.Hovered() {
			return
		}
		ui.Row(c).Absolute().Right(4).Top(0).Gap(4).Children(func() {
			label := "置顶"
			if w.IsAlwaysOnTop() {
				label = "取消置顶"
			}
			control := func(label string) bool {
				b := ui.ButtonBase(c.Key(label)).Padding(4, 10).Radius(12).Background(ui.RGBA(0, 0, 0, 0.65)).Label(label)
				b.Children(func() { ui.Text(c, label).FontSize(12).TextColor(white) })
				return b.Clicked()
			}
			translation := "显示译文"
			if a.settings.DesktopTranslation {
				translation = "隐藏译文"
			}
			if control(translation) {
				a.settings.DesktopTranslation = !a.settings.DesktopTranslation
				a.saveSettings()
				w.Invalidate()
			}
			if control(label) {
				w.SetAlwaysOnTop(!w.IsAlwaysOnTop())
				w.Invalidate()
			}
			if control("关闭") {
				a.post(w.Close)
			}
		})
	})
}
