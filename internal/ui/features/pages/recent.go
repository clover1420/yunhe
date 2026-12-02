package pages

import (
	"github.com/egoist/mygo/ui"

	"lilt/internal/core/navigation"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/base/theme"
)

// RecentInfo is what the app has of the listener's recent plays.
type RecentInfo struct {
	Songs   []qqmusic.Track
	Loaded  bool
	Loading bool
	Err     string
}

// RecentDeps are what the recent page needs from the app it runs in.
type RecentDeps struct {
	Palette theme.Palette
	Route   *navigation.Route

	SignedIn  bool
	OpenLogin func()
	Insets    func(*ui.Context) (top, bottom float32)

	Info      func() RecentInfo
	State     func() *ListState
	ListPage  func(*ui.Context, any, *ui.ListState, func())
	Skeleton  func(*ui.Context, func(*ui.Context))
	PageFoot  func(*ui.Context, func())
	Empty     func(*ui.Context, string)
	TrackRows func(*ui.Context, any, *ListState, []qqmusic.Track, bool, func(*ui.Context), func(*ui.Context))
	Play      func([]qqmusic.Track)
	Reload    func()
}

// RecentPage shows the songs the listener played recently.
func RecentPage(c *ui.Context, d RecentDeps) {
	if !d.SignedIn {
		top, bottom := d.Insets(c)
		ui.Column(c).Grow(1).Padding(top, 0, bottom, 0).Center().Gap(12).Children(func() {
			ui.Text(c, "登录后查看最近播放").FontSize(13).TextColor(d.Palette.Muted)
			if ui.Button(c, "登录 QQ 音乐").Clicked() {
				d.OpenLogin()
			}
		})
		return
	}
	info := d.Info()
	state := d.State()
	content := navigation.Route{Page: navigation.Recent}
	header := func(c *ui.Context) { recentHeader(c, d, info) }
	foot := func(c *ui.Context) {
		d.PageFoot(c, d.Reload)
		if info.Loaded && len(info.Songs) == 0 {
			d.Empty(c, "暂无最近播放")
		}
	}
	if !info.Loaded && info.Loading {
		d.ListPage(c, content, &state.ListState, func() { d.Skeleton(c, header) })
		return
	}
	d.TrackRows(c, content, state, info.Songs, true, header, foot)
}

func recentHeader(c *ui.Context, d RecentDeps, info RecentInfo) {
	Heading(c, d.Palette, "最近播放", "")
	ui.Row(c).AlignItems(ui.Center).Gap(12).Margin(0, 0, 18, 0).Children(func() {
		ui.Box(c).Grow(1)
		if len(info.Songs) > 0 {
			appui.PillButton(c.Key("play-recent"), appui.IconPlay, "播放", d.Palette.Accent, d.Palette.OnAccent).
				OnClick(func() { d.Play(info.Songs) })
		}
		appui.IconButton(c.Key("refresh-recent"), appui.IconReload, 17, d.Palette.Muted, "刷新最近播放").
			Disabled(info.Loading).OnClick(d.Reload)
	})
}
