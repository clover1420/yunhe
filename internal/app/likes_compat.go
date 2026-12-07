package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"lilt/internal/media/netease"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/base/theme"
	"lilt/internal/ui/features/likes"
)

// The hearts and the song menu live in lilt/internal/ui/features/likes; the app keeps
// the listener's like maps and these names while its views still live here.

// These like or unlike a song or an episode with NetEase, and ask which
// episodes the listener likes; tests replace them.
var (
	likeSong      = qqmusic.Like
	likeProgram   = qqmusic.LikeProgram
	programsLiked = qqmusic.ProgramsLiked
)

// copyText puts text on the clipboard; tests replace it.
var copyText = func(text string) error { return mygo.Clipboard.Write(transfer.TextData(text)) }

// likesDeps gathers what the hearts and the song menu need, once a frame.
func (a *app) likesDeps() likes.Deps {
	return likes.Deps{
		Player:         a.pl,
		Palette:        a.pal,
		Profile:        func() *qqmusic.Profile { return a.profile },
		Liked:          &a.liked,
		Programs:       &a.likedPrograms,
		Asked:          &a.askedPrograms,
		LikeGen:        &a.likeGen,
		ProgramLikeGen: &a.programLikeGen,
		Post:           a.post,
		Toast:          &a.toast,
		LikeSong: func(id int64, like bool) error {
			return likeSong(id, like)
		},
		LikeProgram: func(id int64, like bool) error {
			return likeProgram(id, like)
		},
		ProgramsLiked: func(ids []int64) (map[int64]bool, error) {
			return programsLiked(ids)
		},
		NeteaseProfile: func() *qqmusic.Profile { return a.neProfile },
		InLocal: func() bool {
			return a.route.Page == pageLocalLiked || a.route.Page == pageLocalPlaylist
		},
		LikeNetease:    func(id int64, like bool) error { return netease.Like(id, like) },
		LocalSet:       a.setLocalLiked,
		SetPlatformLiked: func(tr *qqmusic.Track, like bool) {
			// Keep the platform's map in step: the local library's write
			// rebuilds the hearts from it.
			if tr.Netease() {
				if a.likedNE == nil {
					a.likedNE = map[int64]bool{}
				}
				if like {
					a.likedNE[tr.ID] = true
				} else {
					delete(a.likedNE, tr.ID)
				}
				return
			}
			if a.likedQQ == nil {
				a.likedQQ = map[int64]bool{}
			}
			if like {
				a.likedQQ[tr.ID] = true
			} else {
				delete(a.likedQQ, tr.ID)
			}
		},
		LocalItems:    a.localSongItems,
		LocalOnly:      func(tr *qqmusic.Track) bool { return a.localOnly[tr.ID] },
		MarkLocalOnly:  a.markLocalOnly,
		OpenLogin:      a.openLogin,
		ShowMain:       a.showMain,
		AfterSongLike: func() {
			// Keep the hearts as they now are, so the next start has them
			// at once.
			if a.pl != nil && a.pl.Cache != nil && a.profile != nil {
				ids := make([]int64, 0, len(a.likedQQ))
				for id, on := range a.likedQQ {
					if on {
						ids = append(ids, id)
					}
				}
				cache, uid := a.pl.Cache, a.profile.UserID
				a.homeWriter.submit(func() { cache.KeepLikedIDs(uid, ids) })
			}
			// The liked songs' playlist changed: load it anew when shown,
			// on QQ Music and on NetEase alike.
			for _, lists := range [][]qqmusic.Playlist{a.mine, a.neMine} {
				for _, pl := range lists {
					if pl.SpecialType == 5 {
						a.invalidatePlaylist(pl.ID)
						// Its first song may have changed: ask the sidebar's
						// cover for it again.
						delete(a.likedCoverAsked, pl.ID)
						if a.route.Page == pagePlaylist && a.route.ID == pl.ID {
							a.loadPlaylist(pl.ID, false)
						}
					}
				}
			}
		},
		Copy:          func(text string) error { return copyText(text) },
		OpenArtist:    a.openArtist,
		OpenAlbum:     func(id int64) { a.openPage(route{Page: pageAlbum, ID: id}) },
		OpenPodcast:   func(id int64) { a.openPage(route{Page: pagePodcast, ID: id}) },
		PlaylistItems: func(m *ui.Menu, tr *qqmusic.Track, pid int64) { a.playlistItems(m, tr, pid) },
	}
}

func (a *app) toggleLike(tr *qqmusic.Track) {
	likes.Toggle(a.likesDeps(), tr)
}

func (a *app) likeCurrent() {
	likes.LikeCurrent(a.likesDeps())
}

func (a *app) askProgramLikes(ids []int64) {
	likes.AskPrograms(a.likesDeps(), ids)
}

func (a *app) programLikesAnswered(uid int64, asked []int64, liked map[int64]bool) {
	likes.ProgramsAnswered(a.likesDeps(), uid, asked, liked)
}

func (a *app) setProgramLiked(id int64, like bool) {
	likes.SetProgramLiked(a.likesDeps(), id, like)
}

func (a *app) likeButton(c *ui.Context, tr *qqmusic.Track, size float32, color ui.Color, surface ...buttonSurface) ui.Element {
	return likes.Button(c, a.likesDeps(), tr, size, color, surface...)
}

// badgedLike is a heart with how many listeners like the song at its upper
// right, once QQ has said: the count sits in a notch of the heart's upper
// right, as cloudy's apps have it.
func (a *app) badgedLike(c *ui.Context, tr *qqmusic.Track, size float32, color ui.Color, surface ...buttonSurface) ui.Element {
	count := a.songFavCount(tr)
	fs := max(9, size*0.44)
	// The slot keeps room for four characters past the heart, so the ones
	// beside it do not move as the count comes and goes.
	slot := 8 + size*0.76 + 2.5*fs + 2
	wrap := ui.Box(c).Width(slot).Height(size + 16).AlignItems(ui.Start)
	wrap.Children(func() {
		if count == "" {
			a.likeButton(c, tr, size, color, surface...)
			return
		}
		d := a.likesDeps()
		shade := color
		if likes.IsLiked(d, tr) {
			shade = theme.Accent(a.pal.Dark, 9)
		}
		likes.ButtonNotched(c, d, tr, size, color, surface...)
		ui.Text(c, count).FontSize(fs).FontWeight(700).FontFeatures("tnum").LineHeight(1).
			TextColor(shade).Absolute().Top(8 - size*0.06 - fs/2).Left(8 + size*0.76).
			SingleLine().PassThrough()
	})
	return wrap
}

// songFavCount returns how many listeners like a song, as its platform
// shows it, asking about each song once: QQ Music's count or NetEase's.
func (a *app) songFavCount(tr *qqmusic.Track) string {
	if tr == nil || tr.ID == 0 {
		return ""
	}
	if a.favAsked == nil {
		a.favAsked = map[int64]bool{}
	}
	if !a.favAsked[tr.ID] {
		a.favAsked[tr.ID] = true
		id := tr.ID
		ne := tr.Netease()
		go func() {
			count := ""
			if ne {
				count, _ = netease.SongLikedCount(-id)
			} else {
				counts, err := songFavDisplays([]int64{id})
				if err != nil {
					return
				}
				count = counts[id]
			}
			if count == "" {
				return
			}
			a.post(func() {
				if a.favCounts == nil {
					a.favCounts = map[int64]string{}
				}
				a.favCounts[id] = count
				a.redraw()
			})
		}()
	}
	return a.favCounts[tr.ID]
}

// songFavDisplays reads how many listeners like songs, as QQ shows it; tests
// replace it.
var songFavDisplays = qqmusic.SongFavDisplays

func (a *app) songMenu(c *ui.Context, tr *qqmusic.Track, size float32, color ui.Color, surface ...buttonSurface) ui.Element {
	return likes.SongMenu(c, a.likesDeps(), tr, size, color, surface...)
}

func (a *app) songItems(tr *qqmusic.Track, pid int64) func(m *ui.Menu) {
	return likes.SongItems(a.likesDeps(), tr, pid)
}

// queueSongItems extends songItems with queue removal for the playback queue list.
func (a *app) queueSongItems(tr *qqmusic.Track, queueIndex int) func(m *ui.Menu) {
	base := a.songItems(tr, 0)
	return func(m *ui.Menu) {
		base(m)
		m.Separator()
		if m.Item("移除歌曲").Chosen() {
			a.pl.Remove(queueIndex)
			if a.pl.Current() == nil {
				a.nowPlaying = false
				a.queueOpen = false
			}
		}
	}
}
