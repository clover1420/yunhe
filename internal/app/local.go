package app

import (
	"lilt/internal/core/library"
	"lilt/internal/media/qqmusic"
)

// loadLocalLibrary reads the likes and playlists kept on this device.
func (a *app) loadLocalLibrary() {
	a.local = library.Load()
	a.localOnly = map[int64]bool{}
	a.localLiked = make(map[int64]bool, len(a.local.Liked))
	for i := range a.local.Liked {
		a.localLiked[a.local.Liked[i].ID] = true
	}
	a.rebuildLiked()
}

// markLocalOnly remembers whether a like exists only on this device.
func (a *app) markLocalOnly(tr *qqmusic.Track, localOnly bool) {
	if tr == nil {
		return
	}
	if a.localOnly == nil {
		a.localOnly = map[int64]bool{}
	}
	if localOnly {
		a.localOnly[tr.ID] = true
	} else {
		delete(a.localOnly, tr.ID)
	}
}

// setLocalLiked adds a song to, or takes it from, the local library, and
// keeps it on disk.
func (a *app) setLocalLiked(tr *qqmusic.Track, like bool) {
	if tr == nil {
		return
	}
	if a.localLiked == nil {
		a.localLiked = map[int64]bool{}
	}
	if like {
		a.localLiked[tr.ID] = true
		found := false
		for i := range a.local.Liked {
			if a.local.Liked[i].ID == tr.ID {
				a.local.Liked[i] = *tr
				found = true
				break
			}
		}
		if !found {
			a.local.Liked = append([]qqmusic.Track{*tr}, a.local.Liked...)
		}
	} else {
		delete(a.localLiked, tr.ID)
		delete(a.localOnly, tr.ID)
		kept := a.local.Liked[:0]
		for _, t := range a.local.Liked {
			if t.ID != tr.ID {
				kept = append(kept, t)
			}
		}
		a.local.Liked = kept
	}
	a.saveLocalLibrary()
	a.rebuildLiked()
}

// saveLocalLibrary writes the local library. It is small enough to keep in
// step with the change that made it, in order.
func (a *app) saveLocalLibrary() {
	_ = library.Save(a.local)
}

// rebuildLiked makes the heart map the union of the platform likes and the
// local ones.
func (a *app) rebuildLiked() {
	n := len(a.likedQQ) + len(a.likedNE) + len(a.localLiked)
	if n == 0 {
		a.liked = nil
		return
	}
	liked := make(map[int64]bool, n)
	for _, set := range []map[int64]bool{a.likedQQ, a.likedNE, a.localLiked} {
		for id := range set {
			liked[id] = true
		}
	}
	a.liked = liked
}
