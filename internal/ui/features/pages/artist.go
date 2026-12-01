package pages

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"lilt/internal/core/navigation"
	"lilt/internal/media/player"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/base/theme"
)

// What an artist's page lists: their songs, the most popular or the
// newest, their albums, their encyclopedia, or their events.
const (
	ArtistHot = iota
	ArtistLatest
	ArtistAlbums
	ArtistWiki
	ArtistEvents
)

var artistTabTitles = [...]string{"歌曲", "歌曲", "专辑", "详情", "动态"}

// ArtistInfo is what the app has of an artist.
type ArtistInfo struct {
	Profile       *qqmusic.ArtistProfile
	Loading       bool
	Err           string
	Followed      bool
	Following     bool
	Latest        []qqmusic.Track
	LatestLoading bool
	LatestErr     string
	Albums        []qqmusic.AlbumProfile
	AlbumsLoaded  bool
	AlbumsLoading bool
	AlbumsMore    bool
	AlbumsErr     string
	Wiki          *qqmusic.SingerWiki
	WikiOpen      map[string]bool
	WikiErr       string
}

// ArtistDeps are what an artist's page needs from the app it runs in.
type ArtistDeps struct {
	Palette theme.Palette
	Route   *navigation.Route
	Player  *player.Player
	Tab     *int

	Info         func() ArtistInfo
	Load         func(int64)
	LoadLatest   func(int64)
	LoadAlbums   func(int64)
	ToggleFollow func(int64)
	ToggleWiki   func(int64, string)
	Centered     func(*ui.Context, string, func())
	Skeleton     func(*ui.Context)
	Tracks       func(*ui.Context, []qqmusic.Track, func(*ui.Context))
	ScrollPage   func(*ui.Context, func())
	PageFoot     func(*ui.Context, func())
	Empty        func(*ui.Context, string)
	AlbumGrid    func(*ui.Context, []qqmusic.AlbumProfile)
	Events       func(*ui.Context)
	CoverFill    func(*ui.Context, string, int, float32)
}

// ArtistPage shows who an artist is over their songs, the most popular or
// the newest, their albums or their events.
func ArtistPage(c *ui.Context, d ArtistDeps, id int64) {
	info := d.Info()
	if info.Profile == nil {
		if !info.Loading {
			d.Centered(c, info.Err, func() { d.Load(id) })
			return
		}
		d.Skeleton(c)
		return
	}
	header := func(c *ui.Context) { ArtistHeader(c, d, info) }
	switch *d.Tab {
	case ArtistWiki:
		d.ScrollPage(c, func() {
			header(c)
			ArtistWikiPage(c, d, info)
		})
		return
	case ArtistAlbums:
		d.ScrollPage(c, func() {
			header(c)
			d.AlbumGrid(c, info.Albums)
			d.PageFoot(c, func() { d.LoadAlbums(id) })
			if info.AlbumsLoaded && len(info.Albums) == 0 {
				d.Empty(c, "暂无专辑")
			}
		})
		return
	case ArtistEvents:
		d.ScrollPage(c, func() {
			header(c)
			d.Events(c)
		})
		return
	}
	songs := info.Profile.Songs
	if *d.Tab == ArtistLatest {
		switch {
		case info.Latest != nil:
			songs = info.Latest
		case info.LatestLoading:
			songs = nil
			header = func(c *ui.Context) {
				ArtistHeader(c, d, info)
				ui.Text(c, "正在加载最新歌曲…").FontSize(13).TextColor(d.Palette.Muted).Margin(30, 0, 0, 0)
			}
		default:
			songs = nil
			header = func(c *ui.Context) {
				ArtistHeader(c, d, info)
				ui.Column(c).Padding(40, 0).Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Text(c, info.LatestErr).TextColor(d.Palette.Muted).FontSize(13)
					if ui.Button(c.Key("retry"), "重试").Clicked() {
						d.LoadLatest(info.Profile.ID)
					}
				})
			}
		}
	}
	d.Tracks(c, songs, header)
}

// ArtistHeader is an artist's photo, name, aliases, counts and actions.
func ArtistHeader(c *ui.Context, d ArtistDeps, info ArtistInfo) {
	p := d.Palette
	ar := info.Profile
	ui.Row(c).Gap(28).AlignItems(ui.End).Padding(0, 0, 8, 0).Children(func() {
		photo := ar.Avatar
		if photo == "" {
			photo = ar.PicURL
		}
		ui.Box(c).Size(PhotoSize, PhotoSize).Radius(PhotoSize/2).Shadow(0, 18, 40, -10, p.CardShade).Children(func() {
			d.CoverFill(c, photo, 600, PhotoSize/2)
		})
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(8).Children(func() {
			ui.Text(c, "歌手").FontSize(12).FontWeight(600).TextColor(p.Accent)
			ui.Text(c, ar.Name).FontSize(30).FontWeight(800).LetterSpacing(-0.6).MaxLines(2).LineHeight(1.2)
			if info.Wiki != nil {
				ArtistFacts(c, p, info.Wiki.Basic)
			}
			var meta []string
			if aka := distinct(append([]string{ar.Trans}, ar.Alias...)); len(aka) > 0 {
				meta = append(meta, strings.Join(aka, " / "))
			}
			if ar.MusicSize > 0 {
				meta = append(meta, fmt.Sprintf("%d 首歌曲", ar.MusicSize))
			}
			if ar.AlbumSize > 0 {
				meta = append(meta, fmt.Sprintf("%d 张专辑", ar.AlbumSize))
			}
			ui.Text(c, strings.Join(meta, " · ")).FontSize(13).TextColor(p.Muted)
			if desc := strings.TrimSpace(ar.BriefDesc); desc != "" {
				ui.Text(c, strings.ReplaceAll(desc, "\n", " ")).FontSize(12.5).TextColor(p.Muted).MaxLines(2).LineHeight(1.45).Margin(2, 0, 0, 0)
			}
			ui.Row(c).Gap(10).Margin(10, 0, 0, 0).Children(func() {
				label, icon, bg, fg := "关注", appui.IconPlus, p.Accent, p.OnAccent
				if info.Followed {
					label, icon, bg, fg = "已关注", appui.IconHeartFill, p.Hover.Over(p.Bg), p.Text
				}
				if appui.PillButton(c.Key("follow"), icon, label, bg, fg).Disabled(info.Following).Clicked() {
					d.ToggleFollow(ar.ID)
				}
			})
		})
	})
	ui.Row(c).AlignItems(ui.Center).Margin(34, 0, 14, 0).Children(func() {
		ui.Text(c, artistTabTitles[*d.Tab]).FontSize(19).FontWeight(700).LetterSpacing(-0.3)
		ui.Spacer(c)
		if appui.Segmented(c.Key("tab"), d.Tab, "热门", "最新", "专辑", "详情") {
			d.Load(ar.ID)
		}
	})
}

// distinct returns ss without empty strings, nor any after its first: an
// artist's translated name is often among their aliases too.
func distinct(ss []string) []string {
	var out []string
	for _, s := range ss {
		if s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// wikiFoldLimit is how long an entry may be to show whole under an artist's
// header, and how many lines it shows before it is folded.
const (
	wikiFoldLimit = 160
	wikiFoldLines = 6
)

// headerFactKeys are the facts shown under an artist's name, in this order;
// every other fact waits in their details.
var headerFactKeys = []string{"外文名", "国籍", "职业", "生日"}

// headerFactAliases are the spellings QQ uses for a header fact.
var headerFactAliases = map[string][]string{
	"生日": {"生日", "出生日期"},
}

// headerFacts picks the header facts from an artist's encyclopedia.
func headerFacts(entries []qqmusic.WikiEntry) []qqmusic.WikiEntry {
	var out []qqmusic.WikiEntry
	for _, key := range headerFactKeys {
		names := headerFactAliases[key]
		if len(names) == 0 {
			names = []string{key}
		}
		for _, e := range entries {
			if slices.Contains(names, e.Key) {
				out = append(out, e)
				break
			}
		}
	}
	return out
}

// ArtistFacts shows an artist's encyclopedia facts across their header, as
// "label: value" pairs that wrap.
func ArtistFacts(c *ui.Context, p theme.Palette, entries []qqmusic.WikiEntry) {
	inline := headerFacts(entries)
	if len(inline) == 0 {
		return
	}
	ui.Row(c).Wrap().AlignItems(ui.Center).GapX(28).GapY(6).Margin(2, 0, 0, 0).Children(func() {
		for _, e := range inline {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, e.Key+"：").FontSize(12.5).TextColor(p.Muted).MaxLines(1).Shrink(0)
				ui.Text(c, e.Value).FontSize(12.5).TextColor(p.Text)
			})
		}
	})
}

// ArtistWikiPage shows an artist's whole encyclopedia: every fact, the
// members of their band, their history and their awards.
func ArtistWikiPage(c *ui.Context, d ArtistDeps, info ArtistInfo) {
	w := info.Wiki
	if w == nil {
		msg := info.WikiErr
		if msg == "" {
			msg = "资料加载中…"
		}
		ui.Text(c, msg).FontSize(13).TextColor(d.Palette.Muted).Margin(40, 0, 0, 0)
		return
	}
	p := d.Palette
	if len(w.Basic) > 0 {
		wikiSection(c, "基本资料", func(c *ui.Context) {
			ui.Column(c).Gap(7).Children(func() {
				for _, e := range w.Basic {
					wikiFact(c, p, e)
				}
			})
		})
	}
	if len(w.Members) > 0 {
		wikiSection(c, "组合成员", func(c *ui.Context) {
			ui.Row(c).Wrap().GapX(40).GapY(18).Children(func() {
				for _, m := range w.Members {
					wikiMember(c, p, m)
				}
			})
		})
	}
	for _, e := range w.Other {
		wikiSection(c, e.Key, func(c *ui.Context) {
			if strings.Contains(e.Key, "荣誉") || strings.Contains(e.Key, "获奖") {
				wikiAwards(c, d, info, e)
				return
			}
			wikiLongText(c, d, info, e)
		})
	}
}

// wikiSection is one named part of an artist's encyclopedia.
func wikiSection(c *ui.Context, title string, body func(*ui.Context)) {
	ui.Column(c).Gap(10).Margin(26, 0, 0, 0).Children(func() {
		ui.Text(c, title).FontSize(15).FontWeight(700).LetterSpacing(-0.2)
		body(c)
	})
}

// wikiFact is one label and value, the label in the margin.
func wikiFact(c *ui.Context, p theme.Palette, e qqmusic.WikiEntry) {
	ui.Row(c).Gap(4).AlignItems(ui.Start).Children(func() {
		ui.Text(c, e.Key+"：").FontSize(12.5).TextColor(p.Muted).Width(70).MaxLines(1).Shrink(0)
		ui.Text(c, e.Value).FontSize(12.5).TextColor(p.Text).LineHeight(1.6).Grow(1).Shrink(1).MinWidth(0)
	})
}

// wikiMember is one member of a band: their name over the rest of their
// profile.
func wikiMember(c *ui.Context, p theme.Palette, m qqmusic.WikiMember) {
	nameKey, name := memberName(m.Entries)
	ui.Column(c).Gap(6).MinWidth(220).Shrink(1).Children(func() {
		if name != "" {
			ui.Text(c, name).FontSize(13.5).FontWeight(600)
		}
		for _, e := range m.Entries {
			if e.Key == nameKey {
				continue
			}
			wikiFact(c, p, e)
		}
	})
}

// memberName is the entry a member is named by: their own name.
func memberName(entries []qqmusic.WikiEntry) (key, value string) {
	for _, want := range []string{"中文名", "姓名", "名字", "艺名"} {
		for _, e := range entries {
			if e.Key == want {
				return e.Key, e.Value
			}
		}
	}
	return "", ""
}

// wikiLongText is an entry of an artist's history or awards, folded to a
// few lines until asked to show whole.
func wikiLongText(c *ui.Context, d ArtistDeps, info ArtistInfo, e qqmusic.WikiEntry) {
	long := utf8.RuneCountInString(e.Value) > wikiFoldLimit
	open := info.WikiOpen[e.Key]
	ui.Column(c).Gap(6).Children(func() {
		text := ui.Text(c, e.Value).FontSize(12.5).TextColor(d.Palette.Text).LineHeight(1.7)
		if long && !open {
			text.MaxLines(wikiFoldLines)
		}
		if !long {
			return
		}
		label := "展开"
		if open {
			label = "收起"
		}
		if link := ui.Link(c, label, "").TextColor(d.Palette.Accent); link.Clicked() {
			d.ToggleWiki(info.Profile.ID, e.Key)
		}
	})
}

// awardFoldLines is how many awards show before the rest are folded.
const awardFoldLines = 10

// wikiAwards shows an artist's awards a line each, left aligned, as QQ
// writes them without the padding it aligns them with.
func wikiAwards(c *ui.Context, d ArtistDeps, info ArtistInfo, e qqmusic.WikiEntry) {
	open := info.WikiOpen[e.Key]
	var lines []string
	for _, line := range strings.Split(e.Value, "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			lines = append(lines, strings.Join(fields, " "))
		}
	}
	shown := lines
	if !open && len(lines) > awardFoldLines {
		shown = lines[:awardFoldLines]
	}
	ui.Column(c).Gap(5).Children(func() {
		for _, line := range shown {
			ui.Text(c, line).FontSize(12.5).TextColor(d.Palette.Text).LineHeight(1.5)
		}
		if len(lines) <= awardFoldLines {
			return
		}
		label := "展开"
		if open {
			label = "收起"
		}
		if ui.Link(c, label, "").TextColor(d.Palette.Accent).Clicked() {
			d.ToggleWiki(info.Profile.ID, e.Key)
		}
	})
}
