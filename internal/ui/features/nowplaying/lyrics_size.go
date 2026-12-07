package nowplaying

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"lilt/internal/core/settings"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/base/theme"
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

// LyricsSizeTrigger opens the size the lyrics are read in, from the top bar:
// a slider between two A's, with the lyrics themselves as the preview. Each
// step is kept at once, so there is nothing to dismiss.
func LyricsSizeTrigger(c *ui.Context, d Deps) {
	open := d.LyricsSizeOpen
	m := ui.MenuBase(c.Key("lyrics-size"), open)
	b := m.Trigger.Height(30).Padding(0, 9).Shrink(0).Radius(999).AlignItems(ui.Center).
		Justify(ui.Center).FocusRing(false).Label("歌词字号").Tooltip("歌词字号")
	npToolSurface(c, b, *open)
	b.Children(func() { ui.Text(c, "Aa").FontSize(13).FontWeight(600).LetterSpacing(-0.2) })
	m.Popup(func(panel ui.Element) {
		value := LyricsFontSize(d.Settings)
		panel.AttachTo(b, ui.AnchorBottomEnd, ui.AnchorTopEnd).Margin(10, 0, 0, 0).
			Width(252).Padding(16, 16, 12, 16).Gap(12).Radius(14).Material(glass.Blur{Radius: 28}).
			Background(theme.Neutral(true, 2).Alpha(0.94)).Border(0.5, white.Alpha(0.16)).
			Shadow(0, 14, 36, -6, theme.Shade(8)).TextColor(white).Label("歌词字号")
		panel.Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "歌词字号").FontSize(12.5).FontWeight(600).TextColor(white.Alpha(0.92)).Grow(1)
				ui.Textf(c, "%.0f%%", value/LyricsFontSizeDefault*100).FontSize(11.5).FontWeight(600).FontFeatures("tnum").
					TextColor(white.Alpha(0.78)).Background(white.Alpha(0.09)).Padding(2, 8).Radius(999)
			})
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				smaller := ui.ButtonBase(c.Key("smaller")).Radius(6).FocusRing(false).Label("歌词字号减小")
				appui.MediaFeedback(smaller, white.Alpha(0.42))
				smaller.Children(func() { ui.Text(c, "A").FontSize(11).FontWeight(600) })
				if smaller.Clicked() {
					setLyricsFontSize(d, value-3)
				}
				lyricsSizeSlider(c, d, value)
				larger := ui.ButtonBase(c.Key("larger")).Radius(6).FocusRing(false).Label("歌词字号增大")
				appui.MediaFeedback(larger, white.Alpha(0.76))
				larger.Children(func() { ui.Text(c, "A").FontSize(16).FontWeight(600) })
				if larger.Clicked() {
					setLyricsFontSize(d, value+3)
				}
			})
			ui.Box(c).Height(0.5).Background(white.Alpha(0.08))
			reset := ui.ButtonBase(c.Key("reset")).Padding(5, 9).Margin(0, 0, 0, -9).
				AlignSelf(ui.Start).Radius(8).FocusRing(false).Label("恢复歌词字号")
			appui.MediaFeedback(reset, white.Alpha(0.68))
			reset.Children(func() { ui.Text(c, "恢复默认").FontSize(12).FontWeight(500) })
			if reset.Clicked() {
				setLyricsFontSize(d, LyricsFontSizeDefault)
			}
		})
	})
}

// setLyricsFontSize keeps a new size for the lyrics, between what the
// controls offer, and tells the app to save it.
func setLyricsFontSize(d Deps, size float64) {
	d.Settings.LyricsFontSize = min(LyricsFontSizeMax, max(LyricsFontSizeMin, size))
	if d.LyricsSizeChanged != nil {
		d.LyricsSizeChanged(true)
	}
}

// lyricsSizeSlider sets the lyrics' size between the smallest and largest,
// and keeps each step.
func lyricsSizeSlider(c *ui.Context, d Deps, current float64) {
	const knob, track = float32(15), float32(4)
	value := current
	s := ui.SliderBase(c, &value, LyricsFontSizeMin, LyricsFontSizeMax).Grow(1).Height(28).
		PaddingX(knob / 2).Cursor(ui.CursorPointer).FocusRing(false).Label("调整歌词字号")
	if s.Changed() {
		d.Settings.LyricsFontSize = value
		if d.LyricsSizeChanged != nil {
			d.LyricsSizeChanged(true)
		}
	}
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		fraction := float32((value - LyricsFontSizeMin) / (LyricsFontSizeMax - LyricsFontSizeMin))
		fill := white.Alpha(0.86)
		if s.Hovered() || s.Pressed() || s.FocusVisible() {
			fill = white
		}
		left, width := r.X+knob/2, r.W-knob
		x, y := left+width*fraction, r.Y+r.H/2
		p.Fill(ui.Rect{X: left, Y: y - track/2, W: width, H: track}, white.Alpha(0.16), track/2)
		defFrac := float32((LyricsFontSizeDefault - LyricsFontSizeMin) / (LyricsFontSizeMax - LyricsFontSizeMin))
		defX := left + width*defFrac
		p.Fill(ui.Rect{X: defX - 1.5, Y: y - 1.5, W: 3, H: 3}, white.Alpha(0.35), 1.5)
		p.Fill(ui.Rect{X: left, Y: y - track/2, W: x - left, H: track}, fill, track/2)
		if s.Hovered() || s.Pressed() || s.FocusVisible() {
			halo := knob + 6
			p.Fill(ui.Rect{X: x - halo/2, Y: y - halo/2, W: halo, H: halo}, white.Alpha(0.16), halo/2)
		}
		p.Fill(ui.Rect{X: x - knob/2, Y: y - knob/2, W: knob, H: knob}, white, knob/2)
	})
}
