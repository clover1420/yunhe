package app

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"lilt/internal/media/netease"
	"lilt/internal/media/player"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/features/playlistedit"
)

// Editing the listener's playlists lives in lilt/internal/ui/features/playlistedit; the
// app keeps its dialogs and these names while its views still live here.
type nameDialog = playlistedit.NameDialog
type deleteDialog = playlistedit.DeleteDialog

// These edit playlists with QQ Music; tests replace them.
var (
	createPlaylist     = qqmusic.CreatePlaylist
	renamePlaylist     = qqmusic.RenamePlaylist
	addToPlaylist      = qqmusic.AddToPlaylist
	removeFromPlaylist = qqmusic.RemoveFromPlaylist
	deletePlaylist     = qqmusic.DeletePlaylist
	unfavoritePlaylist = qqmusic.UnfavoritePlaylist
)

func (a *app) playlistTools() playlistedit.Deps {
	return playlistedit.Deps{
		Profile:   func() *qqmusic.Profile { return a.profile },
		Mine:      &a.mine,
		Saved:     &a.saved,
		Playlists: &a.playlists,
		Naming:    &a.naming,
		Deleting:  &a.deleting,
		Post:      a.post,
		Toast:     &a.toast,
		ShowMain:  a.showMain,
		OpenLogin: a.openLogin,
		OpenPlaylist: func(id int64) {
			a.open(route{Page: pagePlaylist, ID: id})
		},
		ReloadPlaylist: func(id int64) {
			if a.route.Page == pagePlaylist && a.route.ID == id {
				a.loadPlaylist(id, false)
			}
		},
		LeaveRemoved: func(id int64) {
			// Leave no way back to its page, and leave it for the page before.
			gone := func(r route) bool { return r.Page == pagePlaylist && r.ID == id }
			a.history = slices.DeleteFunc(a.history, gone)
			a.forward = slices.DeleteFunc(a.forward, gone)
			if gone(a.route) {
				r := route{Page: pageHome}
				if n := len(a.history); n > 0 {
					r, a.history = a.history[n-1], a.history[:n-1]
				}
				a.show(r)
			}
		},
		Create:     func(name string) (*qqmusic.Playlist, error) { return createPlaylist(name) },
		Rename:     func(id int64, name string) error { return renamePlaylist(id, name) },
		Add:        func(pid, id int64) error { return addToPlaylist(pid, id) },
		Remove:     func(pid, id int64) error { return removeFromPlaylist(pid, id) },
		Delete:     func(id int64) error { return deletePlaylist(id) },
		Unfavorite: func(id int64) error { return unfavoritePlaylist(id) },

		Cache:             func() *player.Cache { return a.pl.Cache },
		Invalidate:        a.invalidatePlaylist,
		MarkSynced:        a.markPlaylistSynced,
		PutPlaylist:       a.putPlaylist,
		SavePlaylist:      a.savePlaylistCache,
		SaveUserPlaylists: a.saveUserPlaylistsCache,
	}
}

func (a *app) editable(id int64) *qqmusic.Playlist {
	return playlistedit.Editable(a.playlistTools(), id)
}

// neteasePlaylistTools is the playlist editing tools of NetEase's account.
// NetEase's playlists are shown with negative IDs; the calls unwrap them.
func (a *app) neteasePlaylistTools() playlistedit.Deps {
	t := a.playlistTools()
	t.Profile = func() *qqmusic.Profile { return a.neProfile }
	t.Mine, t.Saved = &a.neMine, &a.neSaved
	t.OpenLogin = a.openNeteaseLogin
	t.Cache = nil
	t.SaveUserPlaylists = func() {}
	t.LoadPlaylists = func(uid int64) (made, saved []qqmusic.Playlist, err error) {
		neMade, neSaved, err := netease.UserPlaylists(uid)
		return netease.ToPlaylists(neMade), netease.ToPlaylists(neSaved), err
	}
	t.Create = func(name string) (*qqmusic.Playlist, error) {
		p, err := netease.CreatePlaylist(name)
		if err != nil {
			return nil, err
		}
		q := netease.ToPlaylist(*p)
		return &q, nil
	}
	t.Rename = func(id int64, name string) error {
		if id < 0 {
			return netease.RenamePlaylist(-id, name)
		}
		return renamePlaylist(id, name)
	}
	t.Add = func(pid, id int64) error {
		if pid < 0 {
			return netease.AddToPlaylist(-pid, -id)
		}
		return addToPlaylist(pid, id)
	}
	t.Remove = func(pid, id int64) error {
		if pid < 0 {
			return netease.RemoveFromPlaylist(-pid, -id)
		}
		return removeFromPlaylist(pid, id)
	}
	t.Delete = func(id int64) error {
		if id < 0 {
			return netease.DeletePlaylist(-id)
		}
		return deletePlaylist(id)
	}
	t.Unfavorite = func(id int64) error {
		if id < 0 {
			// NetEase has no endpoint for this here; leave the shelf entry.
			return nil
		}
		return unfavoritePlaylist(id)
	}
	return t
}

func (a *app) newNeteasePlaylist(tr *qqmusic.Track) {
	playlistedit.New(a.neteasePlaylistTools(), tr)
	if a.naming.Open {
		a.naming.Netease = true
	}
}

func (a *app) savedPlaylist(id int64) *qqmusic.Playlist {
	return playlistedit.Saved(a.playlistTools(), id)
}

func (a *app) loadMine(uid int64) {
	playlistedit.LoadMine(a.playlistTools(), uid)
}

func (a *app) newPlaylist(tr *qqmusic.Track) {
	playlistedit.New(a.playlistTools(), tr)
}

func (a *app) startRename(pl *qqmusic.Playlist) {
	playlistedit.StartRename(a.playlistTools(), pl)
}

func (a *app) submitName() {
	tools := a.playlistTools()
	if a.naming.Netease || a.naming.Rename < 0 {
		tools = a.neteasePlaylistTools()
	}
	playlistedit.SubmitName(tools)
}

func (a *app) confirmDelete(pl *qqmusic.Playlist) {
	playlistedit.ConfirmDelete(a.playlistTools(), pl)
}

func (a *app) confirmUnfavorite(pl *qqmusic.Playlist) {
	playlistedit.ConfirmUnfavorite(a.playlistTools(), pl)
}

func (a *app) deleteChosen() {
	tools := a.playlistTools()
	if a.deleting.ID < 0 {
		tools = a.neteasePlaylistTools()
	}
	playlistedit.DeleteChosen(tools)
}

func (a *app) finishPlaylistRemoval(pl qqmusic.Playlist, saved bool, index int, err error) {
	playlistedit.FinishRemoval(a.playlistTools(), pl, saved, index, err)
}

func (a *app) playlistItems(m *ui.Menu, tr *qqmusic.Track, pid int64) {
	if pid < 0 && a.route.Page == pageLocalPlaylist {
		m.Separator()
		if m.Item("从本地歌单中移除").Chosen() {
			a.removeFromLocalPlaylist(-pid, tr.ID)
		}
		return
	}
	if tr.Netease() {
		if pid < 0 {
			m.Separator()
			if m.Item("从网易云歌单中移除").Chosen() {
				a.removeFromNeteasePlaylist(-pid, tr)
			}
		}
		if a.neProfile != nil {
			m.Separator()
			m.Submenu("添加到网易云歌单", func(m *ui.Menu) {
				for i := range a.neMine {
					pl := a.neMine[i]
					if pl.SpecialType == 5 {
						continue
					}
					if m.Item(pl.Name).Chosen() {
						a.addToNeteasePlaylist(pl.ID, tr)
					}
				}
				if m.Item("新建网易云歌单…").Chosen() {
					a.newNeteasePlaylist(tr)
				}
			})
		}
		return
	}
	if pid < 0 {
		// A NetEase playlist cannot hold QQ Music's songs.
		return
	}
	playlistedit.Items(a.playlistTools(), m, tr, pid)
}

func (a *app) addToNeteasePlaylist(pid int64, tr *qqmusic.Track) {
	go func() {
		err := netease.AddToPlaylist(-pid, tr.NeteaseID())
		a.post(func() {
			if err != nil {
				a.toast = "添加失败，请稍后再试"
			} else {
				a.toast = "已添加到网易云歌单"
				a.invalidatePlaylist(pid)
			}
			a.redraw()
		})
	}()
}

func (a *app) removeFromNeteasePlaylist(pid int64, tr *qqmusic.Track) {
	go func() {
		err := netease.RemoveFromPlaylist(-pid, tr.NeteaseID())
		a.post(func() {
			if err != nil {
				a.toast = "移除失败，请稍后再试"
			} else {
				a.toast = "已从网易云歌单中移除"
				a.invalidatePlaylist(pid)
				if a.route.Page == pagePlaylist && a.route.ID == pid {
					a.loadPlaylist(pid, false)
				}
			}
			a.redraw()
		})
	}()
}
