package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/core/library"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/base/theme"
	"lilt/internal/ui/features/pages"
)

// localEditState is a local playlist being made, renamed or deleted.
type localEditState struct {
	Open   bool
	ID     int64
	Name   string
	Delete bool
	Add    *qqmusic.Track // a song to put in a new playlist
}

func (a *app) localPage(c *ui.Context) { pages.LocalPage(c, a.localDeps()) }

func (a *app) localDeps() pages.LocalDeps {
	return pages.LocalDeps{
		Palette:     a.pal,
		Art:         a.art,
		Route:       &a.route,
		Description: a.collectionDescription,
		Info:        a.localInfo,
		State:       func() *pages.ListState { return &a.pageState().tracks },
		TrackRows: func(c *ui.Context, key any, state *pages.ListState, tracks []qqmusic.Track, covers bool, header, foot func(*ui.Context)) {
			a.trackRowsWithKey(c, key, state, tracks, covers, header, foot)
		},
		Empty: a.empty,
		Play: func(songs []qqmusic.Track) {
			if a.pl.Shuffle() {
				a.pl.ToggleShuffle()
			}
			a.pl.PlayQueue(songs, firstPlayable(songs))
		},
		PlayShuffle: func(songs []qqmusic.Track) {
			if !a.pl.Shuffle() {
				a.pl.ToggleShuffle()
			}
			a.pl.PlayQueue(songs, firstPlayable(songs))
		},
	}
}

// localInfo is the songs of the local page shown.
func (a *app) localInfo() pages.LocalInfo {
	if a.route.Page == pageLocalLiked {
		return pages.LocalInfo{Title: "我喜欢的", Kind: "收藏", Songs: a.local.Liked}
	}
	if pl := a.findLocalPlaylist(a.route.ID); pl != nil {
		return pages.LocalInfo{Title: pl.Name, Kind: "歌单", Songs: pl.Tracks}
	}
	return pages.LocalInfo{Title: "本地歌单", Kind: "歌单"}
}

func (a *app) findLocalPlaylist(id int64) *library.Playlist {
	for i := range a.local.Playlists {
		if a.local.Playlists[i].ID == id {
			return &a.local.Playlists[i]
		}
	}
	return nil
}

// localSongItems adds the local playlist actions to a song's menu, and takes
// the song out of the local playlist it is listed in.
func (a *app) localSongItems(m *ui.Menu, tr *qqmusic.Track) {
	m.Separator()
	m.Submenu("添加到本地歌单", func(m *ui.Menu) {
		for i := range a.local.Playlists {
			pl := a.local.Playlists[i]
			if m.Item(pl.Name).Chosen() {
				a.addToLocalPlaylist(pl.ID, tr)
			}
		}
		if len(a.local.Playlists) > 0 {
			m.Separator()
		}
		if m.Item("新建本地歌单…").Chosen() {
			a.newLocalPlaylist(tr)
		}
	})
}

func (a *app) addToLocalPlaylist(id int64, tr *qqmusic.Track) {
	pl := a.findLocalPlaylist(id)
	if pl == nil || tr == nil {
		return
	}
	for _, t := range pl.Tracks {
		if t.ID == tr.ID {
			a.toast = "这首歌已在该歌单中"
			return
		}
	}
	pl.Tracks = append(pl.Tracks, *tr)
	a.saveLocalLibrary()
	a.toast = "已添加到「" + pl.Name + "」"
	a.redraw()
}

func (a *app) removeFromLocalPlaylist(plID, trackID int64) {
	pl := a.findLocalPlaylist(plID)
	if pl == nil {
		return
	}
	kept := pl.Tracks[:0]
	for _, t := range pl.Tracks {
		if t.ID != trackID {
			kept = append(kept, t)
		}
	}
	pl.Tracks = kept
	a.saveLocalLibrary()
	a.toast = "已从本地歌单中移除"
	a.redraw()
}

func (a *app) newLocalPlaylist(add *qqmusic.Track) {
	a.localEdit = localEditState{Open: true, Add: add}
}

func (a *app) renameLocalPlaylist(pl *library.Playlist) {
	if pl == nil {
		return
	}
	a.localEdit = localEditState{Open: true, ID: pl.ID, Name: pl.Name}
}

func (a *app) confirmDeleteLocalPlaylist(pl *library.Playlist) {
	if pl == nil {
		return
	}
	a.localEdit = localEditState{Open: true, ID: pl.ID, Name: pl.Name, Delete: true}
}

// applyLocalEdit creates, renames or deletes the local playlist the dialog
// named.
func (a *app) applyLocalEdit() {
	e := &a.localEdit
	name := strings.TrimSpace(e.Name)
	if e.Delete {
		kept := a.local.Playlists[:0]
		for _, pl := range a.local.Playlists {
			if pl.ID != e.ID {
				kept = append(kept, pl)
			}
		}
		a.local.Playlists = kept
		a.saveLocalLibrary()
		e.Open = false
		if a.route.Page == pageLocalPlaylist && a.route.ID == e.ID {
			a.open(route{Page: pageLocalLiked})
		}
		a.redraw()
		return
	}
	if name == "" {
		return
	}
	if e.ID == 0 {
		id := time.Now().UnixNano()
		a.local.Playlists = append(a.local.Playlists, library.Playlist{ID: id, Name: name})
		if e.Add != nil {
			a.addToLocalPlaylist(id, e.Add)
		}
		e.Open = false
		a.toast = "已新建本地歌单「" + name + "」"
		a.redraw()
		return
	}
	if pl := a.findLocalPlaylist(e.ID); pl != nil {
		pl.Name = name
		a.saveLocalLibrary()
		a.toast = "已重命名本地歌单"
	}
	e.Open = false
	a.redraw()
}

// localEditDialog names a local playlist, or confirms deleting one.
func (a *app) localEditDialog(c *ui.Context) {
	e := &a.localEdit
	if !e.Open {
		return
	}
	p := a.pal
	ui.DialogBase(c.Key("local-edit"), &e.Open, func(backdrop, panel ui.Element) {
		backdrop.Background(theme.Ink.Alpha(0.35))
		panel.Width(330).Padding(26, 26, 22, 26).Gap(8).AlignItems(ui.Stretch)
		a.pane(panel, 20, false)
		if e.Delete {
			ui.Text(c, "删除本地歌单").FontSize(19).FontWeight(700)
			ui.Text(c, "确定删除「"+e.Name+"」吗？歌单里的歌不会从本地喜欢中删除。").
				FontSize(12.5).TextColor(p.Muted).LineHeight(1.45)
		} else {
			ui.Text(c, "本地歌单").FontSize(19).FontWeight(700)
			in := ui.TextInput(c.Key("local-name"), &e.Name).Placeholder("歌单名").Label("名称").FontSize(13).AutoFocus()
			if in.Submitted() {
				a.applyLocalEdit()
			}
		}
		ui.Row(c).Gap(10).AlignItems(ui.Center).Margin(16, 0, 0, 0).Children(func() {
			if neteaseTextLink(c.Key("cancel"), "取消", p.Muted).Clicked() {
				e.Open = false
			}
			ui.Box(c).Grow(1)
			label := "保存"
			if e.Delete {
				label = "删除"
			}
			if appui.PillButton(c.Key("ok"), nil, label, p.Accent, p.OnAccent).Clicked() {
				a.applyLocalEdit()
			}
		})
	})
}
