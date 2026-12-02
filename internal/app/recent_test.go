package app

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/media/qqmusic"
)

// frameUntil renders frames until label shows, as posted answers arrive in
// another goroutine.
func frameUntil(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := tt.Find(label); ok {
			return
		}
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("missing %q", label)
}

func recentApp() *app {
	a := newTestApp()
	a.postFn = func(fn func()) { fn() }
	a.settings = defaultSettings()
	a.profile = &qqmusic.Profile{UserID: 42, Nickname: "小明"}
	return a
}

// The sidebar opens recent plays, which lists what the account played and plays it in order.
func TestRecentPageListsAndPlays(t *testing.T) {
	old := readPlayRecently
	t.Cleanup(func() { readPlayRecently = old })
	calls := make(chan struct{}, 4)
	readPlayRecently = func() ([]qqmusic.RecentPlay, error) {
		calls <- struct{}{}
		return []qqmusic.RecentPlay{
			{Track: qqmusic.Track{ID: 1, MID: "songOne", Name: "春日影", Artists: []qqmusic.Artist{{Name: "MyGO!!!!!"}}}, Count: 2},
			{Track: qqmusic.Track{ID: 2, MID: "songTwo", Name: "迷星叫", Artists: []qqmusic.Artist{{Name: "MyGO!!!!!"}}}, Count: 1},
		}, nil
	}
	a := recentApp()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("最近播放"); err != nil {
		t.Fatal(err)
	}
	if a.route != (route{Page: pageRecent}) {
		t.Fatalf("route %+v", a.route)
	}
	wait(t, calls, "recent plays")
	frameUntil(t, tt, "春日影")
	if a.recent == nil || a.recent.counts[1] != 2 {
		t.Fatalf("play counts: %+v", a.recent)
	}
	if err := tt.Click("播放"); err != nil {
		t.Fatal(err)
	}
	if a.pl.Current() == nil || a.pl.Current().ID != 1 || len(a.pl.Queue()) != 2 {
		t.Fatal("play action did not start recent songs")
	}
}

// Signed out, the recent page asks for login without requesting personal data.
func TestRecentRequiresLogin(t *testing.T) {
	old := readPlayRecently
	t.Cleanup(func() { readPlayRecently = old })
	readPlayRecently = func() ([]qqmusic.RecentPlay, error) {
		t.Error("recent plays requested while signed out")
		return nil, nil
	}
	a := newTestApp()
	a.settings = defaultSettings()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("最近播放"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("登录后查看最近播放"); !ok {
		t.Fatal("signed-out hint missing")
	}
}

// A track starting to play is reported once, and the next one on its start.
func TestReportRecentPlayOncePerTrack(t *testing.T) {
	old := reportPlayRecent
	t.Cleanup(func() { reportPlayRecent = old })
	reports := make(chan int64, 8)
	reportPlayRecent = func(id int64) error { reports <- id; return nil }
	a := recentApp()
	first := qqmusic.Track{ID: 11, MID: "first", Name: "第一首"}
	second := qqmusic.Track{ID: 12, MID: "second", Name: "第二首"}
	a.reportRecentPlay(&first)
	if id := wait(t, reports, "first recent report"); id != 11 {
		t.Fatalf("reported %d", id)
	}
	// The same track starting again, as a restored session would, is not a
	// new play while it is the one last reported.
	a.reportRecentPlay(&first)
	select {
	case id := <-reports:
		t.Fatalf("reported the same track twice: %d", id)
	case <-time.After(50 * time.Millisecond):
	}
	a.reportRecentPlay(&second)
	if id := wait(t, reports, "second recent report"); id != 12 {
		t.Fatalf("reported %d", id)
	}
}

// A failed read leaves the retry in place, and refresh asks again.
func TestRecentRetryAndRefresh(t *testing.T) {
	old := readPlayRecently
	t.Cleanup(func() { readPlayRecently = old })
	asks := make(chan struct{}, 4)
	fail := true
	readPlayRecently = func() ([]qqmusic.RecentPlay, error) {
		asks <- struct{}{}
		if fail {
			return nil, errors.New("offline")
		}
		return []qqmusic.RecentPlay{{Track: qqmusic.Track{ID: 3, MID: "songThree", Name: "迷跡波"}}}, nil
	}
	a := recentApp()
	a.open(route{Page: pageRecent})
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	wait(t, asks, "recent read")
	frameUntil(t, tt, "重试")
	fail = false
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	wait(t, asks, "recent retry")
	frameUntil(t, tt, "迷跡波")
	if err := tt.Click("刷新最近播放"); err != nil {
		t.Fatal(err)
	}
	wait(t, asks, "recent refresh")
}
