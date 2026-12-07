package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/ui/features/nowplaying"
)

var white = paper

// lyricsPaneChosen is the pane of lyrics the listener chose last: what
// the app starts on, before the player is made. Now Playing shows an
// episode's in place of either.
func (a *app) lyricsPaneChosen() int {
	if a.settings.LyricsStage {
		return paneStage
	}
	return paneLyrics
}

// npTab is a tab of Now Playing: its pane, and what it says.
type npTab struct {
	pane  int
	label string
}

// npTabs returns the tabs of Now Playing, in order, for what plays: ⌘1
// chooses the first, ⌘2 the second, and on.
func (a *app) npTabs() []npTab {
	if tr := a.pl.Current(); tr != nil && tr.ProgramID != 0 {
		tabs := []npTab{{paneProgram, "简介"}}
		if a.captionsShown() {
			tabs = append(tabs, npTab{paneCaptions, "字幕"})
		}
		return append(tabs, npTab{paneQueue, "播放列表"})
	}
	// The comments are not a tab: the bubble by the heart opens them.
	return []npTab{{paneLyrics, "歌词"}, {paneStage, "律动"}, {paneAnalysis, "分析"}, {paneQueue, "播放列表"}, {paneWall, "选歌"}}
}

func (a *app) paneTabs(c *ui.Context) {
	for _, t := range a.npTabs() {
		a.paneTab(c, t.pane, t.label)
	}
}

// choosePane shows pane i in Now Playing, remembering lyrics or the stage,
// whichever was chosen, for the next song.
func (a *app) choosePane(i int) {
	a.npPane = i
	if i != paneLyrics {
		a.lyricsSizeOpen = false
	}
	if (i == paneLyrics || i == paneStage) && a.settings.LyricsStage != (i == paneStage) {
		a.settings.LyricsStage = i == paneStage
		a.settings.Save()
	}
}

// lyricsSizeChanged resets the lyrics' layout after the size changed: a
// different size changes wrapping and line positions even while paused. A
// drag saves once it ends, not every step of it.
func (a *app) lyricsSizeChanged(save bool) {
	a.lyricAt = -2
	// The offset stays where it is, not taken for the listener scrolling.
	a.lyricGlide = nowplaying.NewGlide(a.lyricScroll.Y)
	if save {
		a.lyricsSizeDirty = false
		a.settings.Save()
	} else {
		a.lyricsSizeDirty = true
	}
}

// radioChip says which radio plays, over the title: a click on it, or on
// its cross, leaves the radio, playing on the song.
func (a *app) radioChip(c *ui.Context, name string) {
	icon, exit := iconRadio, "退出电台"
	if name == heartRadio {
		icon, exit = iconHeartFill, "退出心动模式"
	}
	chip := ui.ButtonBase(c.Key("radio-chip")).Gap(5).Padding(3, 6, 3, 8).Margin(0, 0, 4, -8).Radius(999).
		AlignItems(ui.Center).AlignSelf(ui.Start).FocusRing(false).Label(exit).Tooltip(exit)
	bg, fg, cross := ui.Transparent, white.Alpha(0.6), float32(0.5)
	if chip.Hovered() || chip.FocusVisible() {
		bg, fg, cross = veil(2), veil(12), 1
	}
	if chip.Pressed() {
		bg = veil(3)
	}
	motion := ui.Animation{Duration: 140 * time.Millisecond}
	chip.Background(chip.AnimateColor("bg", bg, motion)).TextColor(chip.AnimateColor("fg", fg, motion))
	cross = chip.AnimateTo("cross", cross, motion)
	chip.Children(func() {
		ui.Icon(c, icon).Size(12, 12)
		ui.Text(c, radioLabel(name)).FontSize(11.5).FontWeight(700).LetterSpacing(0.3)
		ui.Icon(c, iconX).Size(11, 11).Opacity(cross)
	})
	if chip.Clicked() {
		a.exitRadio()
	}
}

// npBusy reports whether something in Now Playing is in use: the settings,
// a menu or a popover open, the floating queue, or the progress held.
func (a *app) npBusy() bool {
	return a.settingsOpen || a.stageStyleOpen || a.lyricsSizeOpen ||
		a.queueOpen || a.npScrub.Held || a.npScrub.Active
}

func (a *app) paneTab(c *ui.Context, i int, label string) {
	b := ui.ButtonBase(c.Key(i)).Height(30).Padding(0, 4).AlignItems(ui.Center).Justify(ui.Center).FocusRing(false).Label(label)
	selected := a.npPane == i
	fg := white.Alpha(0.46)
	weight := 500
	switch {
	case selected:
		fg, weight = white, 600
	case b.Hovered() || b.FocusVisible():
		fg = white.Alpha(0.84)
	}
	motion := ui.Animation{Duration: 180 * time.Millisecond}
	fg = b.AnimateColor("fg", fg, motion)
	indScale := b.AnimateTo("ind-scale", 0.4+0.6*b2f(selected), motion)
	indAlpha := b.AnimateTo("ind-alpha", b2f(selected), motion)
	if b.Clicked() {
		a.choosePane(i)
	}
	b.Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(weight).TextColor(fg)
		// A short rule under the tab chosen, growing in as it is.
		ui.Row(c).Absolute().Left(0).Right(0).Bottom(0).Height(2).Justify(ui.Center).PassThrough().Children(func() {
			ui.Box(c).Width(16).Height(2).Radius(1).Background(white.Alpha(0.92)).
				TransformOrigin(0.5, 1).Scale(indScale, 1).Opacity(indAlpha)
		})
	})
}
