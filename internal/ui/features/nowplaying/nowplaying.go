// Package nowplaying owns the view that covers the window with what plays:
// its cover over a backdrop of its own colors, the controls, the tabs, and
// the panes beside the cover. The panes' contents live elsewhere, and are
// called through Deps.
package nowplaying

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/core/settings"
	"lilt/internal/media/art"
	"lilt/internal/media/captions"
	"lilt/internal/media/lyrics"
	"lilt/internal/media/player"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/base/theme"
	"lilt/internal/ui/base/transport"
	"lilt/internal/ui/features/playerbar"
)

var white = theme.Paper

var npSpring = ui.SpringOptions{Duration: 340 * time.Millisecond}

// The panes of Now Playing.
const (
	PaneLyrics = iota
	PaneQueue
	PaneStage
	PaneComments
	PaneProgram
	PaneCaptions
	PaneWall
	PaneAnalysis
)

// Deps are what Now Playing needs from the app it runs in: the player and
// the art it reads directly, the listener's state by pointer, and the panes
// that live elsewhere by callback.
type Deps struct {
	Player   *player.Player
	Settings *settings.Settings
	Art      *art.Cache
	NpScrub  *transport.State
	Bars     *transport.Bar

	NowPlaying    *bool
	Open          *bool
	Motion        *appui.NowPlayingTransition
	Pane          *int
	PaneTop       *float32
	NPArt         **art.Artwork
	BackdropCache *BackdropCache
	GlowColor     *ui.Color
	CoverState    *CoverState
	Volume        *float64
	MutedFrom     *float64
	QueueList     *ui.ListState
	QueueAt       *int
	LyricScroll   *ui.ScrollState
	LyricGlide    *Glide
	LyricAt       *int
	LyricTrack    *int64
	LyricSize     *float32
	LyricSizeAt   *time.Time
	LyricFont     *string
	LyricBrowse   *bool
	LyricResume   *bool
	LyricResumeAt *time.Time

	StageStyleOpen    *bool
	LyricsSizeOpen    *bool
	LyricsSizeDirty   *bool
	LyricsSizeTrigger *ui.Handle
	LyricsSizeChanged func(save bool)

	TopBar func(*ui.Context) float32

	SetButtonsTheme func(dark bool)
	ClearBackdrop   func()
	ResetPanes      func()
	ResetQueue      func()
	ResetWall       func()

	Backdrop         func(*ui.Context, *art.Artwork, ui.Color)
	CommentsFor      func(*qqmusic.Track)
	CaptionsOn       func() bool
	CaptionsShown    func() bool
	LyricsPaneChosen func() int

	PaneTabs func(*ui.Context)

	RadioChip      func(*ui.Context, string)
	ArtistLinks    func(*ui.Context, *qqmusic.Track, ui.Color, ui.Color, ...bool) ui.Element
	Like           func(*ui.Context, *qqmusic.Track, float32, ui.Color, ...appui.ButtonSurface) ui.Element
	SongMenu       func(*ui.Context, *qqmusic.Track, float32, ui.Color, ...appui.ButtonSurface) ui.Element
	Cover          func(*ui.Context, string, int, float32, float32) ui.Element
	Picture        func(*ui.Context, string, float32, float32, float32) ui.Element
	SongItems      func(*qqmusic.Track, int64) func(*ui.Menu)
	QueueSongItems func(*qqmusic.Track, int) func(*ui.Menu)
	Avatar         func(*ui.Context, string, float32, ui.Color)

	Quiet         *QuietState
	QuietShown    func(*ui.Context, ui.Element, *qqmusic.Track, []lyrics.Line, bool) (float32, bool)
	QuietCard     func(*ui.Context, float32, float32)
	OpenComments  func()
	Skeleton      func(*ui.Context)
	StageQuiet    func(*ui.Context, float32, float32, float32)
	StageSkeleton func(*ui.Context, float32, float32)
	BackdropOver  func(*ui.Painter, ui.Rect, ui.Rect, func(float32) float32)

	// Calm is Now Playing as it is left alone: its controls fade and fold.
	Calm *CalmState
	// Busy reports whether something in Now Playing is in use, which keeps
	// it from calming.
	Busy func() bool
	// PaneW is the room the pane beside the cover has, for the lyrics to
	// grow with it; it is set by the view each build.
	PaneW float32

	Wall *WallState

	Analysis      *AnalysisState
	AnalysisScrub *transport.State

	Comments          CommentFeed
	LoadComments      func()
	ToggleCommentLike func(int64)
	CommentSkeleton   func(*ui.Context, int)
	MoreSkeleton      func(*ui.Context)
	Accent            ui.Color

	Captions            *captions.Model
	SyncCaptions        func()
	StartModelDownload  func()
	CancelModelDownload func()
}

// State tracks Now Playing opening and closing, and reports whether it is
// open and whether it has come to rest, open or closed. Call it once a
// build, before the window's content.
func State(c *ui.Context, d Deps) (open, settled bool) {
	open = *d.NowPlaying && d.Player.Current() != nil
	if open != *d.Open {
		*d.Open = open
		// The window buttons light over its dark backdrop, and as the
		// theme over the pages (Windows).
		d.SetButtonsTheme(open)
	}
	return open, d.Motion.AtRest(open)
}

// Layer grows Now Playing out of the bar's cover and shrinks it back there,
// keeping the whole card over both the page and the sidebar. A pull follows
// the pointer, closing when let go far or fast enough.
func Layer(c *ui.Context, d Deps, open, settled bool) {
	m := d.Motion
	w, h := c.Size()
	layer := ui.Box(c.Key("now-playing-layer")).Absolute().Top(0).Left(0).Right(0).Bottom(0)
	m.Still = c.Preferences().ReduceMotion
	spring := npSpring
	_, dy, held := layer.Dragged()
	held = held && open
	if held {
		m.Pull += dy
	}
	if _, vy, ok := layer.DragEnded(); ok && open {
		if m.Pull > h*0.2 || m.Pull > 24 && vy > 700 {
			*d.NowPlaying, open = false, false
			spring.Velocity = -max(vy, 0) / h
		}
	}
	if !held {
		m.Pull = 0
	}
	m.Held = held
	target := float32(0)
	if open {
		target = 1
	}
	var t, shift float32
	if m.Still {
		// Use its alpha for a fade without depending on color animation.
		fade := layer.AnimateColor("fade", white.Alpha(target), ui.Animation{Duration: 200 * time.Millisecond})
		t = float32(fade.A) / 255
	} else {
		t = layer.AnimateTo("open", target, ui.Animation{Spring: spring})
	}
	if held {
		shift = layer.Jump("pull", ui.Rubberband(m.Pull, 0, h, h))
	} else {
		shift = layer.AnimateTo("pull", 0, ui.Animation{Spring: npSpring})
	}
	fresh, was := m.T <= 0 && t > 0, m.T
	m.T, m.Shift = t, shift
	if m.AtRest(open) != settled {
		c.AnimationFrame() // let the covered page and bar come or go
	}
	if t <= 0 && !open && was <= 0 || d.Player.Current() == nil {
		// Closed: nothing to paint or click.
		// Its backdrop goes with it: the canvas, and the GPU
		// texture it holds, would otherwise stay for the rest of
		// the session, invisible.
		d.ClearBackdrop()
		layer.Invisible()
		d.ResetPanes()
		return
	}
	if fresh {
		// Lay out the cover before its first visible frame.
		layer.Opacity(0)
		c.AnimationFrame()
	} else if m.Still {
		layer.Opacity(max(t, 0))
	}
	if !open {
		// On its way out, the window under it takes the clicks.
		layer.IgnoreInput(true)
	}
	layer.Children(func() {
		card := ui.Box(c.Key("card")).Absolute().Top(0).Left(0).Right(0).Bottom(0)
		var x, y float32
		if !m.Still {
			k := 1 - clamp01(t)
			from := m.FromRect()
			x, y = from.X*k, from.Y*k
			card.Top(y).Left(x).Right((w - from.X - from.W) * k).Bottom((h - from.Y - from.H) * k).
				Radius(appui.NPFromRadius*k + 28*clamp01(shift/120)).Clip()
			if shift != 0 {
				s := 1 - 0.12*clamp01(shift/h)
				card.TransformOrigin(0.5, 0).Scale(s, s).Translate(0, shift)
			}
		}
		card.Children(func() {
			ui.Box(c.Key("canvas")).Absolute().Top(-y).Left(-x).Size(w, h).
				Children(func() { View(c, d) })
		})
	})
}

// View fills the window with what plays: its cover over a slow drift of its
// own colors, the controls, and lyrics that follow the song.
func View(c *ui.Context, d Deps) {
	pl := d.Player
	tr := pl.Current()
	// The covered player bar stops building once this layer settles, so
	// keep our time labels ticking independently of paint-only animations.
	transport.TickTimes(c, pl)
	w, h := c.Size()
	cover := d.Art.Get(coverURL(tr.Album.PicURL, d.Settings.CoverQuality), art.Backdrop)
	if cover != nil && cover.Failed {
		// A cover QQ serves only as a thumbnail: the largest of them.
		cover = d.Art.Get(qqmusic.Sized(tr.Album.PicURL, 600), art.Backdrop)
	}
	// The colors stay the last song's while its cover loads, rather than
	// going gray between the two.
	shown := cover
	if cover == nil && tr.Album.PicURL != "" {
		shown = *d.NPArt
	}
	*d.NPArt = shown
	tint := theme.Neutral(true, 9)
	if shown != nil && !shown.Failed {
		tint = shown.Tint
	}
	accent := tint.Mix(white, 0.45)
	// The light of the line sung takes the cover's own color, lightened as
	// the lyrics beside it are.
	*d.GlowColor = accent

	bg := theme.Neutral(true, 1)
	if t := d.Motion.T; t < 1 && !d.Motion.Still {
		bg = bg.Alpha(smoothstep(0, 0.35, t))
	}
	root := ui.Box(c.Key("now-playing")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Background(bg).TextColor(white)
	// Keep the controls visible while the pointer is in their detached menu
	// or size popover. The pointer is over the view whenever it is in the window.
	pointerIn := root.Hovered() || *d.StageStyleOpen || *d.LyricsSizeOpen || d.LyricsSizeTrigger.Focused(c)
	calm := Calmness(c, d, root, root.Hovered())
	root.Children(func() {
		bloom := ui.Box(c.Key("bloom")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough()
		if t := d.Motion.T; t < 1 && !d.Motion.Still {
			from := d.Motion.FromRect()
			s := 1 + 0.3*(1-clamp01(t))
			bloom.Opacity(smoothstep(0.05, 0.55, t)).
				TransformOrigin((from.X+from.W/2)/w, (from.Y+from.H/2)/h).Scale(s, s)
		}
		bloom.Children(func() { d.Backdrop(c, shown, tint) })
		// Over the backdrop, which is positioned too: positioned elements
		// paint over those in the flow.
		ui.Column(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Children(func() { body(c, d, tr, cover, accent, w, h, pointerIn, calm) })
		CalmCover(c, d)
	})
}

func body(c *ui.Context, d Deps, tr *qqmusic.Track, art *art.Artwork, accent ui.Color, w, h float32, pointerIn bool, calm float32) {
	pl := d.Player
	d.CommentsFor(tr)
	// An episode has what it is about and its captions in place of lyrics;
	// a song, lyrics in place of those.
	switch program := tr.ProgramID != 0; {
	case program && (*d.Pane == PaneWall || *d.Pane == PaneAnalysis):
		*d.Pane = PaneQueue
	case program && (*d.Pane == PaneLyrics || *d.Pane == PaneStage):
		*d.Pane = PaneProgram
		if d.CaptionsOn() {
			*d.Pane = PaneCaptions
		}
	case program && *d.Pane == PaneCaptions && !d.CaptionsShown():
		*d.Pane = PaneProgram
	case !program && (*d.Pane == PaneProgram || *d.Pane == PaneCaptions):
		*d.Pane = d.LyricsPaneChosen()
	}
	if *d.Pane != PaneQueue {
		d.ResetQueue()
	}
	if *d.Pane != PaneWall {
		d.ResetWall()
	}
	{
		m := d.Motion
		// One bar over the whole view: the chevron closes it on the left,
		// the tabs sit centered, and the pane's own tool on the right. It
		// drags the window, and shows while the pointer is in it.
		Header(c, d, w, pointerIn)
		if *d.Pane == PaneStage {
			// The stage takes the whole view: the lyrics are the show, the
			// controls a slim bar at the foot.
			Stage(c, d, tr, accent)
			stageBar(c, d, tr, art, accent, calm)
			return
		}
		if *d.Pane == PaneWall {
			// The wall takes the whole view too, under the song playing.
			WallPane(c, d, tr, art, accent, w, h, pointerIn)
			return
		}
		if *d.Pane == PaneAnalysis {
			// The analysis takes the whole view too.
			AnalysisPane(c, d, tr, art, accent, w, h)
			return
		}

		cs := d.Calm
		infoH, under := float32(52), float32(npRestGuess-80)
		if cs != nil {
			if cs.InfoH > 0 {
				infoH = cs.InfoH
			}
			if cs.Under > 0 {
				under = cs.Under
			}
		}
		lay := CalmLay(calm)
		bar := d.TopBar(c)
		big := func(room, below float32) float32 {
			return min(npSideMax(w), room-npTitleGap-infoH-below)
		}
		coverA := big(h-bar-npRowFoot-2*(TabsHeight+npTabsGap)-2*npTabsGap, under)
		coverC := coverA
		if d.Settings.NpCalm && cs != nil {
			coverC = max(coverA, big(h-bar-npCalmFoot, under-cs.FoldedTotal()))
		}
		// With some slack, for a window resized about the threshold not to
		// go between the two at every step.
		card := func(cover float32, was bool) bool {
			if was {
				return cover < npCardCover+npCardSlack
			}
			return cover < npCardCover
		}
		wasA, wasC := cs != nil && cs.CardA, cs != nil && cs.CardC
		cardA, cardC := card(coverA, wasA), card(coverC, wasC)
		if cs != nil {
			cs.CardA, cs.CardC = cardA, cardC
		}
		cardS := max(72, min(112, (h-bar)*0.2))
		side := float32(npSideLeast)
		if !cardA {
			side = max(side, coverA)
		}
		if !cardC {
			side = max(side, coverC)
		}
		// What is in the column is as wide as the cover as it is now, for
		// the progress and the controls to line up with it; the room the
		// column keeps past it, for the calm cover, stays empty.
		inner := float32(npSideLeast)
		switch {
		case cardA && !cardC:
			inner = max(inner, lerp(cardS, coverC, lay))
		case !cardA:
			inner = max(inner, lerp(coverA, coverC, lay))
		}
		// Narrow, the heart and menu go under the artist: beside the title
		// they would leave it a few letters. By the column awake, which
		// calming does not change.
		stacked := cardA || max(npSideLeast, coverA) < npStackWidth
		foot := lerp(npRowFoot, npCalmFoot, lay)
		padX := npSideX(w)
		d.PaneW = w - padX - padX - side - npGapX(w)
		// A breath over the column: the cover and all under it sit a little
		// lower, clear of the tabs.
		ui.Row(c.Key("np-row")).Grow(1).Padding(32, padX, foot, padX).Gap(npGapX(w)).AlignItems(ui.Stretch).Children(func() {
			var coverTop float32
			var coverEl ui.Element
			var infoEl ui.Element
			hasInfo := false
			npCover := func(size float32) {
				coverEl = ui.Box(c.Key("cover-morph")).Size(size, size).AlignSelf(ui.Start)
				m.Morph(c, coverEl).Children(func() {
					Cover(c, pl, d.CoverState, d.Motion, tr, art, size)
				})
			}
			col := ui.Column(c.Key("np-side")).Width(inner).Justify(ui.Center).Gap(0)
			col.Children(func() {
				coverTop = ui.Box(c.Key("cover-top")).Height(0).LayoutBounds().Y
				// A card going over to a cover over the title: how far.
				k := float32(0)
				if cardA && !cardC {
					k = lay
				}
				titleSize := float32(22)
				if cardA {
					titleSize = lerp(19, 22, k)
				}
				info := func() {
					if r := pl.Radio(); r != "" {
						d.RadioChip(c, r)
					}
					appui.MusicText(c, tr.Name).FontSize(titleSize).FontWeight(700).LetterSpacing(-0.3).SingleLine()
					d.ArtistLinks(c, tr, white.Alpha(0.6), white, true).FontSize(15).SingleLine()
				}
				switch {
				case cardA:
					// The card, and on the way to a cover over the title:
					// the cover and what plays placed by hand, each between
					// where the card has it and where the cover would.
					cover := lerp(cardS, coverC, k)
					if cardC {
						cover = cardS
					}
					cardH := max(cardS, infoH)
					// Room for what plays under the cover is made by the
					// time it fades in there, halfway.
					blockH := max(cardH, cover+(npTitleGap+infoH)*clamp01(k*2))
					ui.Box(c.Key("np-card")).Width(inner).Height(blockH).Children(func() {
						ui.Box(c.Key("np-card-cover")).Absolute().Left(0).Top(lerp((cardH-cardS)/2, 0, k)).Children(func() {
							npCover(cover)
						})
						// What plays cannot slide across the cover growing
						// under it: it fades out beside the cover, and in
						// under it.
						infoEl = ui.Column(c.Key("np-info")).Absolute().Gap(4)
						hasInfo = true
						if k < 0.5 {
							infoEl.Left(cover + 16).Top((max(cover, infoH) - infoH) / 2).Width(max(40, inner-cover-16)).Opacity(1 - k*2)
						} else {
							infoEl.Left(0).Top(cover + npTitleGap).Width(inner).Opacity(k*2 - 1)
						}
						infoEl.Children(info)
					})
				default:
					npCover(lerp(coverA, coverC, lay))
					if stacked {
						infoEl = ui.Column(c.Key("np-info")).Margin(npTitleGap, 0, 0, 0).Gap(4).Children(info)
						hasInfo = true
					}
				}
				if stacked {
					gap := float32(6)
					if cardA {
						gap = lerp(14, 6, k)
					}
					// The heart at the left, the menu at the right, as under
					// a song in a list. Calm, they fold up.
					m.Rise(Fold(c, d, "np-actions", calm, func() {
						ui.Row(c.Key("np-actions")).Padding(gap, 0, 10, 0).Margin(0, -6, 0, -6).Gap(14).AlignItems(ui.Center).Children(func() {
							d.Like(c.Key("like"), tr, 20, white.Alpha(0.7), appui.MediaSurface)
							CommentButton(c, d, 20, white.Alpha(0.7))
							ui.Spacer(c)
							d.SongMenu(c.Key("more"), tr, 20, white.Alpha(0.7), appui.MediaSurface)
						})
					}), 3)
					// Folded, what plays keeps some room under it.
					ui.Box(c).Height(10 * lay)
				} else {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Margin(npTitleGap+8, 0, 18, 0).Children(func() {
						infoEl = ui.Column(c.Key("np-info")).Grow(1).Shrink(1).MinWidth(0).Gap(4).Children(info)
						hasInfo = true
						m.Rise(Fade(ui.Row(c.Key("np-actions")).Gap(8).AlignItems(ui.Center), CalmFade(calm)), 3).Children(func() {
							d.Like(c.Key("like"), tr, 22, white.Alpha(0.7), appui.MediaSurface)
							CommentButton(c, d, 22, white.Alpha(0.7))
							d.SongMenu(c.Key("more"), tr, 22, white.Alpha(0.7), appui.MediaSurface).Margin(0, -8, 0, 0)
						})
					})
				}
				// Everything from here down goes under the cover: its height,
				// measured without asking where the cover ended, keeps the
				// cover's size still as the quality's badge comes and goes.
				ctrlTop := ui.Box(c.Key("np-controls-top")).Height(0).LayoutBounds().Y
				m.Rise(transport.Scrubber(c.Key("np-scrub"), pl, d.Settings.ProgressEffectMode(), d.NpScrub, white.Alpha(0.18), white.Alpha(0.9), 16, accent.Mix(white, 0.35)), 2)
				// As tall with the quality's badge as without it: the badge goes
				// while the next song loads, and the column would move with it.
				m.Rise(Fold(c, d, "np-times", calm, func() {
					ui.Row(c).Height(16).AlignItems(ui.Center).Children(func() {
						ui.Text(c, appui.Clock(pl.Position())).FontSize(11).FontFeatures("tnum").TextColor(white.Alpha(0.5))
						ui.Spacer(c)
						qualityBadge(c, pl.Stream(), pl.Current())
						ui.Spacer(c)
						status := "-" + appui.Clock(pl.Duration()-pl.Position())
						if pl.Loading() {
							status = "正在缓冲…"
						}
						ui.Text(c, status).FontSize(11).FontFeatures("tnum").TextColor(white.Alpha(0.5))
					})
				}), 2)
				// Calm, the controls fold up: what plays is all there is.
				m.Rise(Fold(c, d, "np-transport", calm, func() {
					ui.Box(c).Padding(14, 0, 18, 0).Children(func() {
						playerbar.Transport(c, pl, white, white.Alpha(0.45), accent, 28, appui.MediaSurface)
					})
				}), 3)
				m.Rise(Fold(c, d, "np-volume", calm, func() {
					ui.Row(c.Key("np-volume-row")).Justify(ui.Center).Children(func() {
						playerbar.VolumeSlider(c, d.Volume, d.MutedFrom, pl, white.Alpha(0.7), white.Alpha(0.18), 180, appui.MediaSurface)
					})
				}), 4)
				// How tall what plays and what goes under it came out awake,
				// for the cover's sizes in the next frame.
				end := ui.Box(c.Key("np-end")).Height(0).LayoutBounds().Y
				if cs != nil && calm == 0 && hasInfo {
					ib, underNow := infoEl.LayoutBounds(), end-ctrlTop
					if ib.H > 0 && underNow > 0 {
						if math.Abs(float64(ib.H-cs.InfoH)) > 0.5 || math.Abs(float64(underNow-cs.Under)) > 0.5 {
							cs.InfoH, cs.Under = ib.H, underNow
							c.AnimationFrame()
						}
					}
				}
			})
			// The rest of the column's room, for the lyrics to stay put.
			ui.Box(c.Key("np-side-room")).Width(side-inner).Margin(0, -npGapX(w), 0, 0)

			pane := ui.Column(c.Key("pane")).Grow(1).Basis(0).MinWidth(0)
			m.Rise(pane, 2)
			pane.Children(func() {
				// The pane starts level with the cover beside it, but below the
				// tabs, which come and go with the pointer: they sit out of the
				// flow, never over it. It stays put as the view calms.
				b := pane.LayoutBounds()
				if b.H > 0 && coverTop > 0 && calm == 0 {
					if top := max(coverTop-b.Y, 16); top != *d.PaneTop {
						*d.PaneTop = top
						c.AnimationFrame()
					}
				} else if b.H <= 0 {
					c.AnimationFrame() // not laid out yet: the next frame places it
				}
				// Eased: going over to the card or back moves the cover's top,
				// which the lyrics would follow in one jump.
				ui.Box(c).Height(pane.AnimateTo("pane-top", *d.PaneTop, ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.EaseInOut}))
				switch *d.Pane {
				case PaneLyrics:
					LyricsPane(c, d, tr, h, func() float32 {
						if r := coverEl.LayoutBounds(); r.H > 0 {
							return max(80, r.H*0.5)
						}
						return 0
					})
				case PaneComments:
					CommentsPane(c, d)
				case PaneProgram:
					ProgramPane(c, tr)
				case PaneCaptions:
					CaptionsPane(c, d, tr, h)
				default:
					QueuePane(c, d)
				}
			})
		})
	}
}

// npToolSurface styles a top bar tool: weightless at rest, a soft
// translucent wash under the pointer, pressed or open, and its text bright.
func npToolSurface(c *ui.Context, b ui.Element, open bool) {
	bg, fg := ui.Transparent, white.Alpha(0.65)
	if b.Hovered() || b.FocusVisible() {
		bg, fg = white.Alpha(0.09), white
	}
	if b.Pressed() {
		bg = white.Alpha(0.14)
	}
	if open {
		bg, fg = white.Alpha(0.14), white
	}
	motion := ui.Animation{Duration: 140 * time.Millisecond}
	b.Background(b.AnimateColor("tool-bg", bg, motion)).TextColor(b.AnimateColor("tool-fg", fg, motion))
}

// Header is the single bar over Now Playing: the chevron closes the view on
// the left, clear of the window's own buttons; the tabs sit centered over
// the window; and the pane's own tool sits on the right, clear of the
// buttons too. The bar drags the window, and shows with the pointer.
func Header(c *ui.Context, d Deps, w float32, pointerIn bool) {
	bar := d.TopBar(c)
	tb := c.TitleBar()
	gap := float32(22)
	if w < 960 {
		gap = 14
	}
	ui.Box(c.Key("np-header")).Absolute().Top(0).Left(0).Right(0).Height(bar).DragWindow().Children(func() {
		Reveal(ui.Box(c.Key("np-header-controls")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough(), pointerIn).Children(func() {
			ui.Row(c).Absolute().Top(0).Bottom(0).Left(max(16, tb.Left+12)).AlignItems(ui.Center).Children(func() {
				if collapseButton(c.Key("close")).Clicked() {
					*d.NowPlaying = false
				}
			})
			ui.Row(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Justify(ui.Center).AlignItems(ui.Center).PassThrough().Children(func() {
				ui.Row(c.Key("tabs")).Gap(gap).AlignItems(ui.Center).Children(func() { d.PaneTabs(c) })
			})
			ui.Row(c).Absolute().Top(0).Bottom(0).Right(max(16, tb.Right+12)).AlignItems(ui.Center).Children(func() {
				switch *d.Pane {
				case PaneLyrics:
					LyricsSizeTrigger(c, d)
				case PaneStage:
					stageStyleButton(c, d)
				}
			})
		})
	})
}

// npMaxWidth is how wide the cover and the pane beside it go, at most.
// Now Playing grows with its window rather than keeping to a column in the
// middle of it: in a wide window the room beside the cover's column, the
// gap after it, the cover and the lyrics' type all grow, so that the
// lyrics, still set from the left, take the width rather than leaving its
// right empty. Past npMaxWidth the two keep together in the middle.
const npMaxWidth = 1680

// npSideX is how far in from the sides of a view w wide the cover's column
// and the pane are: a share of the width, at least 72.
func npSideX(w float32) float32 {
	return max(72, w*0.075, (w-npMaxWidth)/2)
}

// npGapX is the room between the cover's column and the pane.
func npGapX(w float32) float32 {
	return max(64, min(136, w*0.055))
}

// npSideMax is how large the cover goes in a view w wide, room allowing.
func npSideMax(w float32) float32 {
	return min(w*0.34, 540)
}

// npLyricGrow is how much larger than at its usual size the lyrics are set
// in a pane paneW wide: none up to 640, at most a quarter more.
func npLyricGrow(paneW float32) float32 {
	return max(1, min(1.25, 1+(paneW-640)/1600))
}

// TabsHeight is how tall the row of Now Playing's tabs is, for what is
// under it to start below it.
const TabsHeight = 28

const (
	npTabsGap  = 16 // between the tabs and the cover under them, at least
	npRowFoot  = 44 // under the cover's column, for the lyrics' tools
	npCalmFoot = 28
	// npRestGuess is what goes under the cover, before it is laid out.
	npRestGuess = 270
	// npSideLeast is how narrow the cover's column goes.
	npSideLeast = 280
	// npStackWidth is the column's width under which the heart and menu go
	// under the title rather than beside it.
	npStackWidth = 380
	// npCardCover is how large the cover must come out over the title;
	// smaller, it goes beside it (the card).
	npCardCover = 150
	npCardSlack = 16 // how much larger it must be to leave the card
	npTitleGap  = 28 // between the cover and the title under it
)

// collapseButton uses translucent media controls over the cover's dark
// backdrop, independently of the appearance of the pages underneath it.
func collapseButton(c *ui.Context) ui.Element {
	b := ui.ButtonBase(c).Size(40, 32).Center().Radius(12).Label("收起播放页").Tooltip("收起播放页")
	appui.MediaFeedback(b, theme.Veil(10))
	b.Children(func() { ui.Icon(c, appui.IconDown).Size(20, 20) })
	return b
}

// Reveal fades e in while the pointer is in the window, and out when it
// leaves.
func Reveal(e ui.Element, shown bool) ui.Element {
	pose := ui.Pose{Fade: 1}
	if shown {
		pose = ui.Pose{}
	}
	return e.AnimatePose(pose, ui.Animation{Duration: 200 * time.Millisecond})
}

// qualityBadge marks the stream that plays, subtly so it blends with the
// cover backdrop, led by the app icon of the track's platform.
func qualityBadge(c *ui.Context, st *qqmusic.Stream, tr *qqmusic.Track) {
	if st == nil {
		return
	}
	label := ""
	switch st.Level {
	case "standard":
		label = "标准"
	case "higher":
		label = "较高"
	case "exhigh":
		label = "极高"
	case "lossless":
		label = "无损"
	case "hires":
		label = "Hi-Res"
	case "master":
		label = "臻品母带"
	}
	if label == "" {
		return
	}
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		if tr != nil {
			bg, fg := ui.Hex("#FDDB00"), ui.Hex("#33C079")
			if tr.Netease() {
				bg, fg = ui.Hex("#EA3E3C"), ui.Hex("#ffffff")
			}
			ui.Box(c).Size(11, 11).Shrink(0).Radius(3).Background(bg).Center().Children(func() {
				ui.Icon(c, appui.IconNoteFill).Size(7.5, 7.5).TextColor(fg)
			})
		}
		ui.Text(c, label).FontSize(9.5).FontWeight(600).LetterSpacing(0.6).TextColor(white.Alpha(0.62)).
			Padding(1, 7).Radius(999).Background(white.Alpha(0.08))
	})
}
