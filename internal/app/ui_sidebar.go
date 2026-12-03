package app

import (
	"github.com/egoist/mygo/ui"

	"lilt/internal/media/qqmusic"
)

// localLikedRow is the local likes under the local playlists, as the liked
// songs a platform keeps: "我喜欢的", with the cover of their first song,
// which is the one liked last.
func (a *app) localLikedRow(c *ui.Context, allowHover bool, glide *hoverGlideTarget) {
	selected := a.route.Page == pageLocalLiked && !a.nowPlaying
	b := ui.ButtonBase(c.Key("local-liked")).Height(34).PaddingX(7).Gap(10).Radius(8).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label("我喜欢的")
	glide.Row(b, selected, allowHover && b.Hovered())
	fg := a.styleSidebarItem(c, b, selected, allowHover)
	b.Children(func() {
		cover := ""
		if len(a.local.Liked) > 0 {
			cover = a.local.Liked[0].Album.PicURL
		}
		a.cover(c, cover, 80, 22, 5)
		ui.Text(c, "我喜欢的").FontSize(13).FontWeight(500).TextColor(fg).SingleLine().Shrink(1).MinWidth(0)
	})
	if b.Clicked() {
		a.open(route{Page: pageLocalLiked})
	}
}

// localPlaylistGroup lists the playlists kept on this device, with a button
// to make one and menus to rename or delete them.
func (a *app) localPlaylistGroup(c *ui.Context, allowHover bool, glide *hoverGlideTarget) {
	p := a.pal
	ui.Row(c.Key("local-playlists")).AlignItems(ui.Center).Margin(18, 4, 6, 6).Children(func() {
		b := ui.ButtonBase(c.Key("local-toggle")).Grow(1).Height(26).PaddingX(4).Gap(6).Radius(8).
			AlignItems(ui.Center).Justify(ui.Start).Role(ui.RoleDisclosure).Label("本地歌单")
		if b.Clicked() {
			a.localCollapsed = !a.localCollapsed
		}
		b.Expanded(!a.localCollapsed)
		fg := sidebarForeground(b, p, p.Faint, allowHover)
		b.Children(func() {
			ui.Text(c, "本地歌单").FontSize(11.5).FontWeight(600).TextColor(fg).Grow(1)
			arrow := iconDown
			if a.localCollapsed {
				arrow = iconForward
			}
			ui.Icon(c, arrow).Size(12, 12).TextColor(fg)
		})
		if iconButton(c.Key("new-local"), iconPlus, 13, p.Faint, "新建本地歌单").Size(26, 26).Radius(8).Clicked() {
			a.newLocalPlaylist(nil)
		}
	})
	if a.localCollapsed {
		return
	}
	a.localLikedRow(c, allowHover, glide)
	for i := range a.local.Playlists {
		pl := &a.local.Playlists[i]
		selected := a.route.Page == pageLocalPlaylist && a.route.ID == pl.ID && !a.nowPlaying
		b := ui.ButtonBase(c.Key(pl.ID)).Height(34).PaddingX(7).Gap(10).Radius(8).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label(pl.Name)
		glide.Row(b, selected, allowHover && b.Hovered())
		fg := a.styleSidebarItem(c, b, selected, allowHover)
		b.Children(func() {
			cover := ""
			if len(pl.Tracks) > 0 {
				cover = pl.Tracks[0].Album.PicURL
			}
			a.cover(c, cover, 80, 22, 5)
			ui.Text(c, pl.Name).FontSize(13).FontWeight(500).TextColor(fg).SingleLine().Shrink(1).MinWidth(0)
		})
		b.ContextMenu(func(m *ui.Menu) {
			if m.Item("重命名…").Chosen() {
				a.renameLocalPlaylist(pl)
			}
			m.Separator()
			if m.Item("删除歌单…").Chosen() {
				a.confirmDeleteLocalPlaylist(pl)
			}
		})
		if b.Clicked() {
			a.open(route{Page: pageLocalPlaylist, ID: pl.ID})
		}
	}
}

// sidebarCover is what stands for a playlist in the sidebar. The liked
// songs have no cover of their own: their first song's album art stands for
// them, asked for once so it shows before their page is opened.
func (a *app) sidebarCover(pl *qqmusic.Playlist) string {
	if pl.SpecialType != 5 {
		return pl.Cover()
	}
	if full := a.playlists[pl.ID]; full != nil && len(full.Tracks) > 0 {
		if url := full.Tracks[0].Album.PicURL; url != "" {
			return url
		}
	}
	if a.profile != nil && a.pl != nil && a.pl.Cache != nil &&
		!a.likedCoverAsked[pl.ID] && !a.loadingPl[pl.ID] && a.plErr[pl.ID] == "" {
		if a.likedCoverAsked == nil {
			a.likedCoverAsked = map[int64]bool{}
		}
		a.likedCoverAsked[pl.ID] = true
		a.loadPlaylist(pl.ID, false)
	}
	return pl.Cover()
}

// myPlaylists lists the listener's playlists under a header that opens
// and closes them: those they made, if mine, with a button to make one
// and a menu to rename them.
func (a *app) myPlaylists(c *ui.Context, title string, lists []qqmusic.Playlist, mine bool, collapsed *bool, allowHover bool, glide *hoverGlideTarget, create func(*qqmusic.Track)) {
	if len(lists) == 0 {
		return
	}
	p := a.pal
	ui.Row(c.Key(title)).AlignItems(ui.Center).Margin(18, 4, 6, 6).Children(func() {
		b := ui.ButtonBase(c.Key("toggle")).Grow(1).Height(26).PaddingX(4).Gap(6).Radius(8).
			AlignItems(ui.Center).Justify(ui.Start).Role(ui.RoleDisclosure).Label(title)
		if b.Clicked() {
			*collapsed = !*collapsed
		}
		b.Expanded(!*collapsed)
		fg := sidebarForeground(b, p, p.Faint, allowHover)
		b.Children(func() {
			ui.Text(c, title).FontSize(11.5).FontWeight(600).TextColor(fg).Grow(1)
			arrow := iconDown
			if *collapsed {
				arrow = iconForward
			}
			ui.Icon(c, arrow).Size(12, 12).TextColor(fg)
		})
		if mine && iconButton(c.Key("new"), iconPlus, 13, p.Faint, "新建歌单").Size(26, 26).Radius(8).Clicked() {
			create(nil)
		}
	})
	if *collapsed {
		return
	}
	for i := range lists {
		pl := &lists[i]
		selected := a.route.Page == pagePlaylist && a.route.ID == pl.ID && !a.nowPlaying
		b := ui.ButtonBase(c.Key(pl.ID)).Height(34).PaddingX(7).Gap(10).Radius(8).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label(pl.Name)
		glide.Row(b, selected, allowHover && b.Hovered())
		fg := a.styleSidebarItem(c, b, selected, allowHover)
		b.Children(func() {
			a.cover(c, a.sidebarCover(pl), 80, 22, 5)
			ui.Text(c, pl.Name).FontSize(13).FontWeight(500).TextColor(fg).SingleLine().Shrink(1).MinWidth(0)
		})
		if mine && pl.SpecialType != 5 {
			b.ContextMenu(func(m *ui.Menu) {
				if m.Item("重命名…").Chosen() {
					a.startRename(pl)
				}
				m.Separator()
				if m.Item("删除歌单…").Chosen() {
					a.confirmDelete(pl)
				}
			})
		} else if !mine && pl.ID > 0 {
			b.ContextMenu(func(m *ui.Menu) {
				if m.Item("取消收藏…").Chosen() {
					a.confirmUnfavorite(pl)
				}
			})
		}
		if b.Clicked() {
			a.open(route{Page: pagePlaylist, ID: pl.ID})
		}
	}
}
