package app

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/media/qqmusic"
)

// An artist's encyclopedia loads once beside their page, and its long
// entries fold and unfold.
func TestArtistWikiLoads(t *testing.T) {
	calls := 0
	artistWiki = func(int64) (*qqmusic.SingerWiki, error) {
		calls++
		return &qqmusic.SingerWiki{Basic: []qqmusic.WikiEntry{{Key: "外文名", Value: "Faye Wong"}}}, nil
	}
	defer func() { artistWiki = qqmusic.ArtistWiki }()

	a := newTestApp()
	done := make(chan struct{}, 1)
	a.postFn = func(fn func()) {
		fn()
		done <- struct{}{}
	}
	d := &artistData{profile: &qqmusic.ArtistProfile{Artist: qqmusic.Artist{ID: 12, Name: "王菲"}}}
	a.artists[12] = d

	a.loadArtistWiki(12)
	<-done
	if calls != 1 || !d.wikiLoaded || d.wiki == nil || d.wiki.Basic[0].Value != "Faye Wong" {
		t.Fatalf("after loading: calls %d, data %+v", calls, d)
	}

	a.loadArtistWiki(12)
	if calls != 1 {
		t.Errorf("loaded the wiki again, calls = %d", calls)
	}

	a.toggleArtistWiki(12, "从艺历程")
	if !d.wikiOpen["从艺历程"] {
		t.Error("the entry did not unfold")
	}
	a.toggleArtistWiki(12, "从艺历程")
	if d.wikiOpen["从艺历程"] {
		t.Error("the entry did not fold")
	}
}

// An artist's page shows their short facts under their name, and the long
// facts, the members of their band, their history and their awards below.
func TestArtistWikiSectionsRender(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.artists[7] = &artistData{
		profile: &qqmusic.ArtistProfile{Artist: qqmusic.Artist{ID: 7, Name: "MyGO!!!!!"}},
		wiki: &qqmusic.SingerWiki{
			Basic: []qqmusic.WikiEntry{
				{Key: "外文名", Value: "MyGO!!!!!"},
				{Key: "主要成就", Value: strings.Repeat("奖", 80)},
			},
			Members: []qqmusic.WikiMember{{Entries: []qqmusic.WikiEntry{
				{Key: "中文名", Value: "甲"}, {Key: "职业", Value: "歌手"},
			}}},
			Other: []qqmusic.WikiEntry{{Key: "从艺历程", Value: "2006 年出道。"}},
		},
	}
	a.open(route{Page: pageArtist, ID: 7})
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()

	// The facts sit under the name; the rest of the encyclopedia is on the
	// details tab.
	if _, ok := tt.Find("外文名："); !ok {
		t.Errorf("no %q on the page: %q", "外文名：", tt.Texts())
	}
	if _, ok := tt.Find("组合成员"); ok {
		t.Error("the encyclopedia shows outside its tab")
	}

	a.artistTab = artistWikiTab
	tt.Frame()
	for _, text := range []string{"外文名：", "主要成就：", "组合成员", "从艺历程"} {
		if _, ok := tt.Find(text); !ok {
			t.Errorf("no %q on the details tab: %q", text, tt.Texts())
		}
	}
	if _, ok := tt.Find(strings.Repeat("奖", 80)); !ok {
		t.Error("the long fact is missing")
	}
}

// Switching to the latest songs keeps the header: before they arrive the
// page is a loading note under it, not a skeleton of the whole page.
func TestArtistLatestKeepsHeader(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.artistTab = artistLatest
	a.artists[7] = &artistData{
		profile:       &qqmusic.ArtistProfile{Artist: qqmusic.Artist{ID: 7, Name: "MyGO!!!!!"}},
		latestLoading: true,
	}
	a.open(route{Page: pageArtist, ID: 7})
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()

	if _, ok := tt.Find("MyGO!!!!!"); !ok {
		t.Errorf("the header went away while the latest songs load: %q", tt.Texts())
	}
	if _, ok := tt.Find("正在加载最新歌曲…"); !ok {
		t.Errorf("no loading note: %q", tt.Texts())
	}
}

// The button beside an artist's photo follows them, once signed in.
func TestArtistFollowButton(t *testing.T) {
	asked := make(chan bool, 1)
	followArtist = func(_ int64, follow bool) error {
		asked <- follow
		return nil
	}
	defer func() { followArtist = qqmusic.FollowArtist }()

	a := newTestApp()
	a.settings = defaultSettings()
	a.postFn = func(fn func()) { fn() }
	a.profile = &qqmusic.Profile{UserID: 1}
	a.artists[7] = &artistData{profile: &qqmusic.ArtistProfile{Artist: qqmusic.Artist{ID: 7, Name: "MyGO!!!!!"}}}
	a.open(route{Page: pageArtist, ID: 7})
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()

	if err := tt.Click("关注"); err != nil {
		t.Fatalf("no follow button: %v", err)
	}
	select {
	case follow := <-asked:
		if !follow {
			t.Error("the button unfollowed them")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no follow request")
	}
	if !a.artists[7].profile.Followed {
		t.Error("the artist is not marked as followed")
	}
}
