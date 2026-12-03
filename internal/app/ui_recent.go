package app

import (
	"time"

	"lilt/internal/media/netease"
	"lilt/internal/media/qqmusic"
)

// readPlayRecently lists the account's recently played songs; tests replace it.
var (
	readPlayRecently = qqmusic.PlayRecently
	reportPlayRecent = qqmusic.ReportPlayRecently
)

// recentData is what the app has of the listener's recent plays.
type recentData struct {
	songs    []qqmusic.Track
	counts   map[int64]int
	page     paged
	loadedAt time.Time
}

// loadRecent fetches the listener's recent plays, keeping the list it has
// unless again asks for it anew.
func (a *app) loadRecent(again bool) {
	if a.profile == nil {
		a.recent = nil
		return
	}
	if a.recent != nil && !again {
		return
	}
	d := &recentData{}
	a.recent = d
	d.page.loading = true
	uid, epoch := a.profile.UserID, a.purchasedEpoch
	go func() {
		plays, err := readPlayRecently()
		a.post(func() {
			if a.profile == nil || a.profile.UserID != uid || a.purchasedEpoch != epoch || a.recent != d {
				return
			}
			d.page.loading = false
			if err != nil {
				d.page.err = "最近播放加载失败"
				return
			}
			songs := make([]qqmusic.Track, len(plays))
			counts := make(map[int64]int, len(plays))
			for i, p := range plays {
				songs[i] = p.Track
				if p.Count > 0 {
					counts[p.ID] = p.Count
				}
			}
			d.songs, d.counts = songs, counts
			d.loadedAt = time.Now()
			d.page.loaded, d.page.more = true, false
		})
	}()
}

// reloadRecent fetches the recent plays again, as the refresh button asks.
func (a *app) reloadRecent() { a.loadRecent(true) }

// reportRecentPlay syncs a track that began playing to its platform's recent
// plays, once per play: QQ Music's or NetEase's, whichever the track is from.
// It runs from the player when a track starts to sound, so paused and
// restored tracks are never counted.
func (a *app) reportRecentPlay(tr *qqmusic.Track) {
	if tr == nil || tr.ID == 0 {
		return
	}
	id, ne := tr.ID, tr.Netease()
	seconds := int(tr.Length().Seconds())
	a.post(func() {
		if ne {
			if a.neProfile == nil || a.recentPlayID == id {
				return
			}
			a.recentPlayID = id
			go func() { _ = netease.ReportPlay(-id, seconds) }()
			return
		}
		if a.profile == nil || a.recentPlayID == id {
			return
		}
		a.recentPlayID = id
		go func() { _ = reportPlayRecent(id) }()
	})
}
