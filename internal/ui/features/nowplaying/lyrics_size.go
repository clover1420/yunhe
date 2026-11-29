package nowplaying

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/core/settings"
)

const (
	LyricsFontSizeDefault = 30
	LyricsFontSizeMin     = 18
	LyricsFontSizeMax     = 60
)

// LyricsFontSize is the size the scrolling lyrics are set in, between
// what the buttons offer; zero keeps the original size.
func LyricsFontSize(s *settings.Settings) float64 {
	if s == nil || s.LyricsFontSize <= 0 {
		return LyricsFontSizeDefault
	}
	return min(LyricsFontSizeMax, max(LyricsFontSizeMin, s.LyricsFontSize))
}

// LyricsSizeButton sets the size the lyrics are read in, as cloudy has it:
// a small A, the percentage of the default, and a large A in one capsule
// under the volume, with the lyrics themselves as the preview. Each step is
// kept at once, so there is nothing to dismiss.
func LyricsSizeButton(c *ui.Context, d Deps) {
	current := LyricsFontSize(d.Settings)
	set := func(next float64) {
		next = min(LyricsFontSizeMax, max(LyricsFontSizeMin, next))
		if next == current {
			return
		}
		current = next
		d.Settings.LyricsFontSize = next
		if d.LyricsSizeChanged != nil {
			d.LyricsSizeChanged(true)
		}
	}
	fade := ui.Animation{Duration: 120 * time.Millisecond}
	group := ui.Row(c.Key("lyric-size")).Height(32).Padding(2).Radius(999).AlignItems(ui.Center).
		Background(white.Alpha(0.04))
	group.Children(func() {
		// Every chip keeps its width, whatever it says: one that changed
		// would move the ones beside it from under the pointer.
		chip := func(key, label string, wide float32, body func(fg ui.Color)) ui.Element {
			b := ui.ButtonBase(c.Key(key)).Size(wide, 26).Radius(999).Center().FocusRing(false).
				Label(label).Tooltip(label)
			bg, fg := ui.Transparent, white.Alpha(0.55)
			if b.Hovered() {
				bg, fg = white.Alpha(0.1), white
			}
			b.Background(b.AnimateColor("bg", bg, fade))
			fg = b.AnimateColor("fg", fg, fade)
			b.Children(func() { body(fg) })
			return b
		}
		smaller := chip("smaller", "歌词字号减小", 30, func(fg ui.Color) {
			ui.Text(c, "A").FontSize(11).FontWeight(600).TextColor(fg)
		})
		if smaller.Clicked() {
			set(current - 3)
		}
		scale := chip("scale", "恢复歌词字号", 54, func(fg ui.Color) {
			ui.Textf(c, "%d%%", int(math.Round(current/LyricsFontSizeDefault*100))).FontSize(12).FontFeatures("tnum").TextColor(fg)
		})
		scale.Tooltip("滚动滚轮微调字号，点击恢复 100%")
		scale.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind != ui.InputScroll {
				return false
			}
			switch {
			case ev.DY > 0:
				set(current - 1)
			case ev.DY < 0:
				set(current + 1)
			default:
				return false
			}
			return true
		})
		if scale.Clicked() {
			set(LyricsFontSizeDefault)
		}
		larger := chip("larger", "歌词字号增大", 30, func(fg ui.Color) {
			ui.Text(c, "A").FontSize(16).FontWeight(600).TextColor(fg)
		})
		if larger.Clicked() {
			set(current + 3)
		}
	})
}
