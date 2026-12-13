package app

import (
	"testing"
	"time"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// A paused seek selects the line at the boundary, playback schedules the
// next line, and switching to an instrumental leaves nothing on screen.
func TestDesktopLine(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]netease.Track{{ID: 1}})
	a.pl.SetLyrics(lyrics.Build("[00:01.00]风起\n[00:04.00]雨停", "", ""))
	check := func(want string, wake bool) {
		t.Helper()
		line, next := a.desktopLine(a.pl.Position())
		if line.Text != want || len(line.Words) != 0 || (next > 0) != wake {
			t.Fatalf("at %v got %+v, delay %v, want %q, wake %v", a.pl.Position(), line, next, want, wake)
		}
	}
	check("", false)
	a.pl.Seek(4 * time.Second)
	check("雨停", false)
	a.pl.Seek(time.Second)
	check("风起", false)
	a.pl.Hold(500 * time.Millisecond)
	check("", true)
	a.pl.Hold(2 * time.Second)
	check("风起", true)
	a.pl.Hold(5 * time.Second)
	check("雨停", false)
	a.pl.Cue([]netease.Track{{ID: 2}})
	a.pl.SetLyrics(nil)
	check("", false)
}

// A short YRC word ends on time, a rest sleeps until the next word, and
// the slow word refreshes only during playback.
func TestDesktopWordTiming(t *testing.T) {
	a := newTestApp()
	ms := time.Millisecond
	lines := lyrics.Build("", "[00:00.00]风", "[0,3000](0,30,0)か(500,2500,0)ぜ\n[3000,500](3000,500,0)空")
	a.pl.SetLyrics(lines)
	line, next := a.desktopLine(10 * ms)
	if next != 0 || len(line.Words) != 2 || line.Translation != "" {
		t.Fatalf("paused: %+v, %v", line, next)
	}
	a.settings.DesktopTranslation = true
	a.pl.Hold(0)
	for _, tc := range []struct{ pos, wait time.Duration }{
		{10, 20}, {30, 470}, {1200, 40}, {2990, 10}, {3000, 40}, {3500, 0},
	} {
		line, next := a.desktopLine(tc.pos * ms)
		if next != tc.wait*ms || (line.Translation == "风") != (tc.pos < 3000) {
			t.Fatalf("at %dms got %+v, delay %v", tc.pos, line, next)
		}
	}
}

// Zero-duration punctuation used to disable highlighting for the whole YRC line.
func TestDesktopInstantPunctuation(t *testing.T) {
	a := newTestApp()
	const yrc = "[0,1300](0,300,0)甲(300,0,0),(300,1000,0)乙"
	a.pl.SetLyrics(lyrics.Build("", "", yrc))
	at := 300 * time.Millisecond
	a.pl.Hold(at)
	line, next := a.desktopLine(at - time.Millisecond)
	if len(line.Words) != 3 || next != time.Millisecond {
		t.Fatalf("before comma: %d words, next %v", len(line.Words), next)
	}
	comma, last := line.Words[1], line.Words[2]
	for _, tc := range []struct {
		offset     time.Duration
		mark, word float32
	}{
		{-1, 0, 0}, {0, 1, 0}, {500, 1, 0.5}, {1000, 1, 1},
	} {
		pos := at + tc.offset*time.Millisecond
		if m, w := wordLight(comma, pos, 0), wordLight(last, pos, 0); m != tc.mark || w != tc.word {
			t.Fatalf("at %v: comma %v, last word %v", pos, m, w)
		}
	}
}

// Only punctuation can have zero duration, even when spaces are attached.
func TestDesktopInstantMarkOnly(t *testing.T) {
	for _, tc := range []struct {
		text string
		ok   bool
	}{{"， ", true}, {"…！", true}, {"", false}, {" ", false}, {",字", false}, {"A", false}} {
		line := lyrics.Line{Timed: true, End: time.Second, Words: []lyrics.Word{{Text: tc.text}}}
		if desktopTimed(line) != tc.ok {
			t.Errorf("unexpected timing verdict for %q", tc.text)
		}
	}
}

// A malformed timing unit disables highlighting for the entire line.
func TestDesktopInvalidYRC(t *testing.T) {
	a := newTestApp()
	for _, yrc := range []string{
		"[0,500](0,200,0)风(200,0,0)起",
		"[0,500](200,100,0)风(100,100,0)起",
		"[0,500](0,200,0)风(200,500,0)起",
	} {
		a.pl.SetLyrics(lyrics.Build("", "", yrc))
		a.pl.Hold(0)
		line, next := a.desktopLine(0)
		if line.Text != "风起" || len(line.Words) != 0 || next != 0 {
			t.Fatalf("bad YRC %q got %+v, delay %v", yrc, line, next)
		}
	}
}
