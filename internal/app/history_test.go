package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"lilt/internal/media/qqmusic"
)

// The side buttons of a mouse go back through secondary pages; root visits
// drop the secondary history.
func TestBackAndForward(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.playlists[42] = &qqmusic.Playlist{ID: 42, Name: "飙升榜", Tracks: []qqmusic.Track{{ID: 1, Name: "一张相片"}}}
	tt := ui.NewTester(a.view, 1200, 800)
	charts, list := route{Page: pageCharts}, route{Page: pagePlaylist, ID: 42}
	a.open(charts)
	a.open(list)
	tt.Frame()

	tt.Key(0, ui.KeyBack)
	tt.Frame()
	if a.route != charts {
		t.Fatalf("back went to %+v", a.route)
	}
	a.open(list)
	tt.Frame()
	if a.route != list {
		t.Fatalf("reopening went to %+v", a.route)
	}

	// Back closes Now Playing before it leaves the page under it.
	a.pl.Cue([]qqmusic.Track{{ID: 1, Name: "一张相片"}})
	a.nowPlaying = true
	tt.Frame()
	tt.Key(0, ui.KeyBack)
	tt.Frame()
	if a.nowPlaying || a.route != list {
		t.Fatalf("back with Now Playing open: open %v, page %+v", a.nowPlaying, a.route)
	}

	// Switching root sidebar pages drops the secondary history.
	tt.Key(0, ui.KeyBack)
	tt.Frame()
	a.switchRoot(route{Page: pageCharts})
	a.open(route{Page: pagePlaylist, ID: 42})
	tt.Frame()
	a.switchRoot(route{Page: pageHome})
	if a.route != (route{Page: pageHome}) || len(a.history) != 0 {
		t.Fatalf("root switch kept secondary history: route %+v history %v", a.route, a.history)
	}
}
