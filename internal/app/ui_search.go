package app

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"

	"lilt/internal/media/netease"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/features/pages"
)

// searchResults and searchSuggest search QQ Music; tests replace them.
var (
	searchResults     = qqmusic.SearchPage
	searchResultsFrom = qqmusic.SearchPageSource
	searchSuggest     = qqmusic.SearchSuggestContext
	// mineDetail loads a playlist of the listener's for searchMine.
	mineDetail = qqmusic.PlaylistDetail
	// neteaseSearch looks up NetEase's songs for the search page's second column.
	neteaseSearch = func(q string, limit, offset int) ([]qqmusic.Track, int, error) {
		res, err := netease.SearchPage(q, netease.SearchSongs, limit, offset)
		if err != nil {
			return nil, 0, err
		}
		return netease.ToTracks(res.Songs), res.Total, nil
	}
)

// searchMine is the kind of search that looks through the songs of the
// listener's own playlists, those the sidebar lists as 我的歌单, rather than
// asking QQ Music.
const searchMine = pages.SearchMine

// searchLimit is how many results load at a time.
const searchLimit = 20

// searchData is what a search found, as far as its pages have loaded.
type searchData struct {
	res  qqmusic.SearchResult
	page paged
	ne   neteaseSearchData
}

// neteaseSearchData is the NetEase column of a search, as far as it has loaded.
type neteaseSearchData struct {
	songs []qqmusic.Track
	total int
	page  paged
}

// netSearch reports whether a search's page shows NetEase's songs beside QQ's.
func (a *app) netSearch(r route) bool {
	return a.settings.NeteaseSearch && r.Kind == qqmusic.SearchSongs
}

// search searches for q, of the kind last searched for.
func (a *app) search(q string) {
	q = strings.TrimSpace(q)
	if q == "" {
		return
	}
	kind := a.searched.Kind
	if kind == 0 {
		kind = qqmusic.SearchSongs
	}
	a.searchFor(route{Page: pageSearch, Query: q, Kind: kind})
}

// searchFor opens the page of a search, remembering its query. Searched
// for again, it loads anew.
func (a *app) searchFor(r route) {
	a.rememberSearch(r.Query)
	a.dismissSuggestions()
	if r == a.route {
		a.nowPlaying = false
		a.loadSearch(r, true)
		return
	}
	if a.route.Page == pageSearch {
		// A search made from a search keeps its page: the new query replaces
		// the one shown, so Back leaves the search rather than walking
		// through every query searched before it.
		a.nowPlaying = false
		a.forward = nil
		a.show(r)
		return
	}
	a.open(r)
}

// loadSearch loads the first page of a search, unless it has, or again.
func (a *app) loadSearch(r route, again bool) {
	if d := a.searches[r]; d != nil && !again {
		// A failed first page is not a cached result. Reopening it retries,
		// while loaded pages (including failed pagination) and active loads stay.
		// The listener's playlists may have changed since, so their songs are
		// looked through again.
		if d.page.loading || r.Kind != searchMine && (d.page.loaded || d.page.err == "") {
			return
		}
	}
	d := &searchData{}
	a.searches[r] = d
	a.moreResults(r, d)
	if a.netSearch(r) {
		a.moreNetease(r, d)
	}
}

// moreResults loads the next page of a search. A search done again has
// new data, so the last one's pages land where nothing shows them.
func (a *app) moreResults(r route, d *searchData) {
	if d.page.loading {
		return
	}
	if r.Kind == searchMine {
		a.searchMine(r, d)
		return
	}
	d.page.loading, d.page.err = true, ""
	offset := d.res.NextOffset
	if offset <= 0 {
		offset = d.res.Len()
	}
	source, fetch, fetchFrom := d.res.Source, searchResults, searchResultsFrom
	go func() {
		var res qqmusic.SearchResult
		var err error
		if source == qqmusic.SearchAuto {
			res, err = fetch(r.Query, r.Kind, searchLimit, offset)
		} else {
			res, err = fetchFrom(r.Query, r.Kind, searchLimit, offset, source)
		}
		a.post(func() {
			d.finishPage(res, err)
		})
	}()
}

func (d *searchData) finishPage(res qqmusic.SearchResult, err error) {
	d.page.loading = false
	if err != nil {
		d.page.err = searchErrorMessage(err)
		return
	}
	d.res.Append(res)
	offset := d.res.NextOffset
	if offset <= 0 {
		offset = d.res.Len()
	}
	// Follow the upstream page boundary when unusable entries were filtered.
	// A server can still claim more while sending none.
	d.page.loaded, d.page.more = true, res.Len() > 0 && offset < d.res.Total
}

// neteaseSearchColumn keeps the NetEase list's state apart from QQ's list on
// the same search page.
type neteaseSearchColumn struct{ route route }

// moreNetease loads the next page of the search's NetEase column.
func (a *app) moreNetease(r route, d *searchData) {
	if d.ne.page.loading {
		return
	}
	d.ne.page.loading, d.ne.page.err = true, ""
	offset := len(d.ne.songs)
	go func() {
		songs, total, err := neteaseSearch(r.Query, searchLimit, offset)
		a.post(func() {
			d.ne.finishPage(songs, total, err)
		})
	}()
}

func (d *neteaseSearchData) finishPage(songs []qqmusic.Track, total int, err error) {
	d.page.loading = false
	if err != nil {
		d.page.err = neteaseSearchErrorMessage(err)
		return
	}
	d.songs = append(d.songs, songs...)
	d.total = total
	d.page.loaded = true
	d.page.more = len(songs) >= searchLimit && (total <= 0 || len(d.songs) < total)
}

func neteaseSearchErrorMessage(err error) string {
	var networkError net.Error
	if errors.As(err, &networkError) && networkError.Timeout() {
		return "网易云音乐搜索超时，请检查网络后重试"
	}
	return "网易云音乐搜索失败，请稍后再试"
}

// searchMine finds the songs of the listener's playlists that match r's
// query, loading first those playlists not loaded yet. Those that fail to
// load leave an error under the songs found in the rest, to retry.
func (a *app) searchMine(r route, d *searchData) {
	if a.profile == nil {
		d.page = paged{loaded: true}
		return
	}
	var missing []int64
	for _, pl := range a.mine {
		if a.playlists[pl.ID] == nil {
			missing = append(missing, pl.ID)
		}
	}
	finish := func(extra map[int64]*qqmusic.Playlist, failed int) {
		lists := make([]*qqmusic.Playlist, 0, len(a.mine))
		for _, pl := range a.mine {
			if p := a.playlists[pl.ID]; p != nil {
				lists = append(lists, p)
			} else if p := extra[pl.ID]; p != nil {
				lists = append(lists, p)
			}
		}
		songs := mineMatches(lists, r.Query)
		d.res = qqmusic.SearchResult{Songs: songs, Total: len(songs)}
		d.page = paged{loaded: true}
		if failed > 0 {
			d.page.err = fmt.Sprintf("%d 个歌单加载失败", failed)
		}
	}
	if len(missing) == 0 {
		finish(nil, 0)
		return
	}
	d.page.loading, d.page.err = true, ""
	fetch := mineDetail
	cache := a.pl.Cache
	go func() {
		loaded := make([]*qqmusic.Playlist, len(missing))
		// A few at a time, so a long list of playlists doesn't flood QQ Music.
		slots := make(chan struct{}, 4)
		var wg sync.WaitGroup
		for i, id := range missing {
			wg.Add(1)
			slots <- struct{}{}
			go func() {
				defer func() { <-slots; wg.Done() }()
				if cache != nil {
					if cachedPl, _, ok := cache.LookupPlaylist(id); ok {
						qqmusic.RememberTracks(cachedPl.Tracks)
						loaded[i] = cachedPl
						return
					}
				}
				if pl, err := fetch(id); err == nil {
					if cache != nil && pl != nil {
						cache.KeepPlaylist(pl)
					}
					loaded[i] = pl
				}
			}()
		}
		wg.Wait()
		a.post(func() {
			failed := 0
			extra := make(map[int64]*qqmusic.Playlist, len(missing))
			for i, pl := range loaded {
				if pl == nil {
					failed++
					continue
				}
				extra[missing[i]] = pl
				if a.playlists[missing[i]] == nil && len(a.playlists) < maxCachedPlaylists {
					a.putPlaylist(pl)
				}
			}
			finish(extra, failed)
		})
	}()
}

// mineMatches are the songs of lists with every word of q in their name,
// alias, artists or album, in the order the lists show them, each once.
func mineMatches(lists []*qqmusic.Playlist, q string) []qqmusic.Track {
	words := strings.Fields(strings.ToLower(q))
	seen := map[int64]bool{}
	var songs []qqmusic.Track
	var b strings.Builder
	for _, pl := range lists {
		for _, t := range pl.Tracks {
			if seen[t.ID] {
				continue
			}
			b.Reset()
			b.WriteString(t.Name)
			for _, s := range t.Alias {
				b.WriteString("\n" + s)
			}
			for _, ar := range t.Artists {
				b.WriteString("\n" + ar.Name)
			}
			b.WriteString("\n" + t.Album.Name)
			text := strings.ToLower(b.String())
			match := len(words) > 0
			for _, w := range words {
				if !strings.Contains(text, w) {
					match = false
					break
				}
			}
			if match {
				seen[t.ID] = true
				songs = append(songs, t)
			}
		}
	}
	return songs
}

func searchErrorMessage(err error) string {
	var cooldown *qqmusic.SearchCooldownError
	var protocol *qqmusic.ProtocolError
	var filtered *qqmusic.SearchFilterError
	var networkError net.Error
	switch {
	case errors.As(err, &cooldown):
		return "搜索暂时不可用，请稍后重试"
	case errors.As(err, &protocol) && protocol.Code == 2001:
		return "QQ 音乐拒绝搜索（2001），请确认登录后重试"
	case errors.As(err, &filtered):
		return fmt.Sprintf("QQ 音乐过滤了搜索结果（%d），请稍后重试", filtered.Filter)
	case errors.As(err, &networkError) && networkError.Timeout():
		return "搜索超时，请检查网络后重试"
	default:
		return "搜索失败，请稍后再试"
	}
}

// searchHistoryLimit is how many searches the history keeps.
const searchHistoryLimit = 50

// rememberSearch puts q first in the history of searches, once.
func (a *app) rememberSearch(q string) {
	history := []string{q}
	for _, s := range a.settings.SearchHistory {
		if s != q && len(history) < searchHistoryLimit {
			history = append(history, s)
		}
	}
	a.settings.SearchHistory = history
	a.settings.Save()
}

func (a *app) clearSearchHistory() {
	a.settings.SearchHistory = nil
	a.settings.Save()
}
