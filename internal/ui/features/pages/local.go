package pages

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"lilt/internal/core/navigation"
	"lilt/internal/media/art"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/base/theme"
)

// LocalInfo is what a local library page shows.
type LocalInfo struct {
	Title string
	Kind  string
	Songs []qqmusic.Track
}

// LocalDeps are what a local library page needs from the app it runs in.
type LocalDeps struct {
	Palette     theme.Palette
	Art         *art.Cache
	Route       *navigation.Route
	Description func(*ui.Context, string)

	Info        func() LocalInfo
	State       func() *ListState
	TrackRows   func(*ui.Context, any, *ListState, []qqmusic.Track, bool, func(*ui.Context), func(*ui.Context))
	Empty       func(*ui.Context, string)
	Play        func([]qqmusic.Track)
	PlayShuffle func([]qqmusic.Track)
}

// LocalPage shows the songs of the local likes or of one local playlist.
func LocalPage(c *ui.Context, d LocalDeps) {
	info := d.Info()
	content := *d.Route
	header := func(c *ui.Context) {
		pl := qqmusic.Playlist{Name: info.Title, Tracks: info.Songs}
		if len(info.Songs) > 0 && info.Songs[0].Album.PicURL != "" {
			pl.CoverURL = info.Songs[0].Album.PicURL
		}
		kind := info.Kind
		if kind == "" {
			kind = "收藏"
		}
		description := d.Description
		if description == nil {
			description = func(*ui.Context, string) {}
		}
		actions := func() {
			appui.PillButton(c.Key("play-local"), appui.IconPlay, "播放", d.Palette.Accent, d.Palette.OnAccent).
				Disabled(len(info.Songs) == 0).
				OnClick(func() { d.Play(info.Songs) })
			appui.PillButton(c.Key("shuffle-local"), appui.IconShuffle, "随机播放", d.Palette.Hover.Over(d.Palette.Bg), d.Palette.Text).
				Disabled(len(info.Songs) == 0).
				OnClick(func() { d.PlayShuffle(info.Songs) })
		}
		CollectionHeaderWithCovers(c, Deps{
			Palette:     d.Palette,
			Art:         d.Art,
			Description: description,
		}, &pl, kind, fmt.Sprintf("%d 首单曲", len(info.Songs)), actions)
	}
	foot := func(c *ui.Context) {
		if len(info.Songs) == 0 {
			d.Empty(c, "这里还没有歌曲")
		}
	}
	d.TrackRows(c, content, d.State(), info.Songs, true, header, foot)
}
