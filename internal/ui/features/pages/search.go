package pages

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"lilt/internal/core/navigation"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/base/hoverfx"
	"lilt/internal/ui/base/theme"
)

// SearchMine is the kind of search that looks through the songs of the
// listener's own playlists rather than asking QQ Music.
const SearchMine qqmusic.SearchType = -1

// SearchKinds are the kinds of search, as their tabs show them.
var SearchKinds = []struct {
	Kind        qqmusic.SearchType
	Label, Unit string
}{
	{qqmusic.SearchSongs, "单曲", "首单曲"},
	{qqmusic.SearchArtists, "歌手", "位歌手"},
	{qqmusic.SearchAlbums, "专辑", "张专辑"},
	{SearchMine, "我的歌单", "首歌曲"},
}

// SearchInfo is what a search found, as far as its pages have loaded.
type SearchInfo struct {
	Songs    []qqmusic.Track
	Artists  []qqmusic.ArtistProfile
	Albums   []qqmusic.AlbumProfile
	Users    []qqmusic.User
	Podcasts []qqmusic.Podcast
	Total    int
	Len      int
	Loaded   bool
	Loading  bool
	More     bool
	Err      string
}

// SearchDeps are what a search's page needs from the app it runs in.
type SearchDeps struct {
	Palette theme.Palette
	Route   *navigation.Route
	Sidebar float32
	// Insets are the window's bars: what the page keeps clear at the top
	// and bottom.
	Insets func(*ui.Context) (float32, float32)

	Info func() SearchInfo
	More func()
	Show func(navigation.Route)

	// Dual shows a second column of NetEase's songs beside QQ's.
	Dual          bool
	NeteaseInfo   func() SearchInfo
	NeteaseMore   func()
	NeteaseTracks func(*ui.Context, []qqmusic.Track, func(*ui.Context), func(*ui.Context))
	NeteaseFoot   func(*ui.Context, func())

	Tracks         func(*ui.Context, []qqmusic.Track, func(*ui.Context), func(*ui.Context))
	ScrollPage     func(*ui.Context, func())
	ScrollPageRows func(*ui.Context, func(bool, *hoverfx.Target))
	Skeleton       func(*ui.Context, func(*ui.Context))
	CardsSkeleton  func(*ui.Context)
	PageFoot       func(*ui.Context, func())
	Empty          func(*ui.Context, string)

	ArtistCard func(*ui.Context, *qqmusic.ArtistProfile)
	AlbumGrid  func(*ui.Context, []qqmusic.AlbumProfile)
	UserRow    func(*ui.Context, *qqmusic.User, bool, *hoverfx.Target)
	PodcastRow func(*ui.Context, *qqmusic.Podcast, bool, *hoverfx.Target)
}

// SearchPage shows what a search found, of the kind searched for.
func SearchPage(c *ui.Context, d SearchDeps) {
	info := d.Info()
	r := d.Route
	header := func(c *ui.Context) { searchHeader(c, d, info) }
	foot := func(c *ui.Context) {
		d.PageFoot(c, d.More)
		if info.Loaded && info.Len == 0 {
			d.Empty(c, "没有找到相关结果")
		}
	}
	if r.Kind == qqmusic.SearchSongs && d.Dual && d.NeteaseTracks != nil {
		searchPageDual(c, d, info)
		return
	}
	if r.Kind == qqmusic.SearchSongs || r.Kind == SearchMine {
		if !info.Loaded && info.Loading {
			d.Skeleton(c, header)
			return
		}
		d.Tracks(c, info.Songs, header, foot)
		return
	}
	body := func(allowHover bool, glide *hoverfx.Target) {
		header(c)
		switch r.Kind {
		case qqmusic.SearchArtists:
			ui.Grid(c).Columns(Columns(c, d.Sidebar, 132)).GapX(20).GapY(28).Children(func() {
				for i := range info.Artists {
					d.ArtistCard(c.Key(info.Artists[i].ID), &info.Artists[i])
				}
			})
		case qqmusic.SearchAlbums:
			d.AlbumGrid(c, info.Albums)
		case qqmusic.SearchUsers:
			for i := range info.Users {
				d.UserRow(c.Key(info.Users[i].UserID), &info.Users[i], allowHover, glide)
			}
		case qqmusic.SearchPodcasts:
			for i := range info.Podcasts {
				d.PodcastRow(c.Key(info.Podcasts[i].ID), &info.Podcasts[i], allowHover, glide)
			}
		}
		if !info.Loaded && info.Loading {
			d.CardsSkeleton(c)
			return
		}
		d.PageFoot(c, d.More)
		if info.Loaded && info.Len == 0 {
			d.Empty(c, "没有找到相关结果")
		}
	}
	if d.ScrollPageRows != nil {
		d.ScrollPageRows(c, body)
	} else {
		d.ScrollPage(c, func() { body(true, nil) })
	}
}

// searchPageDual shows QQ Music's songs and NetEase's side by side, each
// scrolling and paging on its own.
func searchPageDual(c *ui.Context, d SearchDeps, qq SearchInfo) {
	ne := SearchInfo{}
	if d.NeteaseInfo != nil {
		ne = d.NeteaseInfo()
	}
	qqHeader := func(c *ui.Context) {
		searchColumnHeader(c, d.Palette, "QQ 音乐", qq.Total, qq.Loaded)
	}
	neHeader := func(c *ui.Context) {
		searchColumnHeader(c, d.Palette, "网易云音乐", ne.Total, ne.Loaded)
	}
	qqFoot := func(c *ui.Context) {
		d.PageFoot(c, d.More)
		if qq.Loaded && qq.Len == 0 {
			d.Empty(c, "没有找到相关结果")
		}
	}
	neFoot := func(c *ui.Context) {
		if d.NeteaseFoot != nil {
			d.NeteaseFoot(c, d.NeteaseMore)
		}
		if ne.Loaded && ne.Len == 0 && ne.Err == "" {
			d.Empty(c, "网易云音乐没有找到相关结果")
		}
	}
	if !qq.Loaded && qq.Loading {
		d.Skeleton(c, func(*ui.Context) {})
		return
	}
	ui.Box(c).Absolute().Fill().Children(func() {
		var top float32
		if d.Insets != nil {
			top, _ = d.Insets(c)
		}
		// A column of a known height: the lists scroll within it, rather than
		// taking the height of their rows, and the header stays clear of the
		// window's bar.
		ui.Column(c).Fill().Children(func() {
			ui.Column(c).Padding(top, 0, 0, 0).Children(func() {
				searchHeader(c, d, qq)
			})
			ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
				ui.Column(c.Key("qq-column")).Grow(1).Basis(0).MinWidth(0).Children(func() {
					d.Tracks(c, qq.Songs, qqHeader, qqFoot)
				})
				ui.Column(c.Key("netease-column")).Grow(1).Basis(0).MinWidth(0).Children(func() {
					d.NeteaseTracks(c, ne.Songs, neHeader, neFoot)
				})
			})
		})
	})
}

// searchColumnHeader names a column and how many songs its search found.
func searchColumnHeader(c *ui.Context, p theme.Palette, label string, n int, loaded bool) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, Pad-12, 10, Pad-12).Children(func() {
		ui.Text(c, label).FontSize(14).FontWeight(600).TextColor(p.Text)
		if loaded {
			ui.Textf(c, "%d 首", n).FontSize(12).TextColor(p.Faint)
		}
	})
}

// searchHeader is what was searched for, how many it found, and the tabs
// of what it may look for instead.
func searchHeader(c *ui.Context, d SearchDeps, info SearchInfo) {
	r := d.Route
	sub := "搜索"
	at := 0
	for i, k := range SearchKinds {
		if k.Kind == r.Kind {
			at = i
			if info.Loaded {
				sub = fmt.Sprintf("搜索 · 找到 %d %s", info.Total, k.Unit)
			}
		}
	}
	Heading(c, d.Palette, "“"+r.Query+"”", sub)
	ui.Row(c).Margin(0, 0, 18, 0).Children(func() {
		labels := make([]string, len(SearchKinds))
		for i, k := range SearchKinds {
			labels[i] = k.Label
		}
		if appui.Segmented(c.Key("kind"), &at, labels...) {
			next := *r
			next.Kind = SearchKinds[at].Kind
			d.Show(next)
		}
	})
}
