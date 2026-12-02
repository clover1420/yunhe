package app

import (
	"github.com/egoist/mygo/ui"

	"lilt/internal/media/qqmusic"
)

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
func (a *app) myPlaylists(c *ui.Context, title string, lists []qqmusic.Playlist, mine bool, collapsed *bool, allowHover bool, glide *hoverGlideTarget) {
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
			a.newPlaylist(nil)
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
		} else if !mine {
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
