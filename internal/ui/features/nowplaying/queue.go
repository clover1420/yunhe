package nowplaying

import (
	"github.com/egoist/mygo/ui"

	"lilt/internal/media/player"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/base/hoverfx"
	"lilt/internal/ui/base/theme"
	"lilt/internal/ui/base/transport"
)

// QueueDeps are what the queue's list needs of the app it draws in.
type QueueDeps struct {
	Player         *player.Player
	Bars           *transport.Bar
	Cover          func(*ui.Context, string, int, float32, float32) ui.Element
	ArtistLinks    func(*ui.Context, *qqmusic.Track, ui.Color, ui.Color, ...bool) ui.Element
	SongItems      func(*qqmusic.Track, int64) func(*ui.Menu)
	QueueSongItems func(*qqmusic.Track, int) func(*ui.Menu)
}

// QueuePane lists the whole queue in play order, the track playing marked
// among the others: a click plays one there, and the list stays as it is.
func QueuePane(c *ui.Context, d Deps) {
	QueueTracks(c, queueDeps(d), d.QueueList, d.QueueAt, theme.Palette{
		Dark: true, Text: white, Muted: white.Alpha(0.55), Faint: white.Alpha(0.4),
		Hover: white.Alpha(0.08), Press: white.Alpha(0.12),
	}).Padding(8, 0, 40, 0)
}

func queueDeps(d Deps) QueueDeps {
	return QueueDeps{Player: d.Player, Bars: d.Bars, Cover: d.Cover, ArtistLinks: d.ArtistLinks, SongItems: d.SongItems, QueueSongItems: d.QueueSongItems}
}

// QueueTracks shares playback and menus between the page and its floating queue.
func QueueTracks(c *ui.Context, q QueueDeps, list *ui.ListState, lastAt *int, p theme.Palette) ui.Element {
	pl := q.Player
	order, at := pl.PlayOrder()
	// Opened, it shows the track playing at its top; after, it follows it
	// as little as keeps it in view.
	if at >= 0 && at != *lastAt {
		if *lastAt < 0 {
			list.ScrollTo(at, ui.Start)
		} else {
			list.ScrollIntoView(at)
		}
		*lastAt = at
	}
	list.Key = func(row int) any { return order[row] }
	view := ui.List(c.Key("queue"), list, len(order)).ItemKey(func(row int) any { return order[row] }).
		Grow(1).MinHeight(0).TextColor(p.Text).Gap(2)
	scroll := ui.Local(view, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	view.TrackScroll(scroll)
	allowHover := hoverfx.ScrollAllowed(c, view, scroll.Y)
	glide := hoverfx.Glide(c, view, hoverfx.HoverTint(p), 12, hoverfx.ListGlideDuration, 0, 0)
	return view.Rows(func(item ui.ListRow) {
		c, r := item.Context, item.Index
		i := order[r]
		tr := &pl.Queue()[i]
		playing := r == at
		menu := q.SongItems(tr, 0)
		if q.QueueSongItems != nil {
			menu = q.QueueSongItems(tr, i)
		}
		row := ui.ButtonBase(c.Key(i)).Height(58).PaddingX(10).Gap(14).Radius(14).AlignItems(ui.Center).FocusRing(false).Label(tr.Name).
			ContextMenu(menu)
		hovered := allowHover && row.Hovered()
		if playing {
			// The row playing shows through the cover's backdrop as frosted
			// white, not the accent green, which would clash with it.
			bg := white.Alpha(0.12)
			switch {
			case row.Pressed():
				bg = white.Alpha(0.2)
			case hovered:
				bg = white.Alpha(0.16)
			}
			row.Background(bg)
		} else {
			glide.Background(row, p, playing, hovered)
		}
		revealed := hoverfx.RowReveal(c, row, hovered)
		if !tr.Playable() {
			row.Opacity(0.4)
		}
		row.Children(func() {
			coverSlot := ui.Box(c).Size(42, 42).Shrink(0)
			iconAlpha := coverSlot.AnimateTo("play-overlay", hoverfx.BoolFloat(revealed && tr.Playable()), ui.Animation{Duration: hoverfx.RowFadeDuration})
			barsAlpha := coverSlot.AnimateTo("bars-overlay", hoverfx.BoolFloat(playing && !revealed && tr.Playable()), ui.Animation{Duration: hoverfx.RowFadeDuration})
			coverSlot.Children(func() {
				q.Cover(c, tr.Album.PicURL, 96, 42, 7)
				if barsAlpha > 0.01 && q.Bars != nil {
					ui.Box(c).Absolute().Fill().Radius(7).Center().Background(theme.Shade(5)).Opacity(barsAlpha).PassThrough().Children(func() {
						ui.Box(c).Size(16, 14).Draw(func(p *ui.Painter, r ui.Rect) {
							lv, live := pl.Levels()
							q.Bars.Step(p.Now(), lv, live)
							transport.DrawBars(p, r, q.Bars, 4, theme.Paper, 2.5)
							if live || q.Bars.Group(0, player.Bands) > 0.01 {
								p.AnimationFrame()
							}
						})
					})
				}
				if iconAlpha > 0.01 {
					ui.Box(c).Absolute().Fill().Radius(7).Center().Background(theme.Shade(5)).Opacity(iconAlpha).PassThrough().Children(func() {
						icon := appui.IconPlay
						if playing && pl.Playing() {
							icon = appui.IconPause
						}
						ui.Icon(c, icon).Size(14, 14).TextColor(theme.Paper)
					})
				}
			})
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				weight := 600
				if playing {
					weight = 700
				}
				appui.MusicText(c, tr.Name).FontSize(14).FontWeight(weight).SingleLine()
				q.ArtistLinks(c, tr, p.Muted, p.Text).FontSize(12.5).SingleLine()
			})
			ui.Text(c, appui.Clock(tr.Length())).FontSize(12).FontFeatures("tnum").TextColor(p.Faint)
		})
		if row.Clicked() && tr.Playable() {
			if playing {
				pl.TogglePlay()
			} else {
				pl.Jump(i)
			}
		}
	})
}
