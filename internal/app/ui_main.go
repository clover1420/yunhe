package app

import (
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/features/nowplaying"
)

const sidebarWidth = 232

func (a *app) view(c *ui.Context) {
	p := a.applyTheme(c)

	if a.cacheMoving {
		a.cacheMigrationView(c)
		return
	}

	a.shortcuts(c)

	if c.Vibrancy() {
		c.Root().Background(ui.Transparent)
	}
	root := ui.Box(c).Fill()
	// The settings, a pane over the page, keep Space for their own controls.
	settingsFocused := a.settingsOpen || a.route.Page == pageSettings && !a.nowPlaying && a.settingsPane.FocusWithin(c)
	if !c.Focused(a.searchBox) && !settingsFocused && !a.lyricsSizeOpen && !a.lyricsSizeTrigger.Focused(c) && !a.square.tagsOpen && !a.square.tagsTrigger.Focused(c) {
		// Space plays and pauses wherever the focus is, as in Music. On
		// the container around everything, it comes before a button the
		// pointer focused, which would take Space as a click; on the
		// window, it would come after.
		root.OnShortcut(0, ui.KeySpace, a.pl.TogglePlay)
		// And where nothing has the focus, as once Now Playing covers the
		// button that had it.
		c.OnShortcut(0, ui.KeySpace, a.pl.TogglePlay)
	}
	if a.pl.Current() != nil {
		nowplaying.PrecompileBackdrop(a.settings.BackdropStyle)
	}
	npOpen, npSettled := a.npState(c)
	if npOpen || a.pl.Current() == nil {
		a.queueOpen = false
	}
	if !npOpen || a.npPane != paneStage {
		a.stageStyleOpen = false
	}
	if !npOpen || a.npPane != paneLyrics {
		a.lyricsSizeOpen = false
	}
	if a.route.Page != pageSquare || npOpen {
		a.square.tagsOpen = false
	}
	root.Children(func() {
		page := ui.Row(c).Fill().AlignItems(ui.Stretch)
		page.Children(func() {
			if npOpen && npSettled {
				// Covered by Now Playing: not built, which would cost each
				// of its frames as much again as the stage itself. Where
				// it is scrolled is the app's (pageStates, navScroll),
				// so it shows again as it was.
				return
			}
			side := ui.Column(c).Width(sidebarWidth)
			// The sidebar takes a breath of the cover as the page does, in
			// whichever surface it shows.
			accent, follows := a.coverAccent()
			follows = follows && a.settings.AccentCover
			tint := func(base ui.Color, amount float32) ui.Color {
				if follows {
					return base.Mix(accent, amount)
				}
				return base
			}
			switch {
			case a.settings.SidebarVibrancy() == mygo.VibrancyNone:
				side.Background(tint(neutral(p.Dark, 3), 0.18))
			case !c.Vibrancy():
				side.Background(p.Sidebar)
			case a.acrylicSidebar(c):
				// Neutral frost quiets the desktop's color while leaving the
				// system acrylic visible beneath.
				side.Background(tint(neutral(p.Dark, 2), 0.16).Alpha(0.5))
			}
			side.Children(func() { a.sidebar(c) })
			// Keyed, so that a popover of the sidebar opening or closing
			// keeps what the page and its bars hold, their edges' fades.
			// A hairline of the sidebar's material parts it from the page,
			// quiet on solid surfaces, softer under Mica and Acrylic.
			ui.Box(c.Key("main")).Grow(1).Background(p.Bg).BorderWidth(0, 0, 0, 1).BorderColor(a.sidebarColors(c).divider).Children(func() {
				a.content(c)
				// The bars float over the page, which scrolls under them:
				// positioned, they paint over it.
				a.pageTop(c)
				a.playerBar(c)
			})
		})
		a.nowPlayingLayer(c, npOpen, npSettled)
		a.splash(c)
	})
	a.settingsPanel(c)
	a.loginDialog(c)
	a.signOutDialog(c)
	a.neteaseLoginDialog(c)
	a.localEditDialog(c)
	a.playlistNameDialog(c)
	a.deletePlaylistDialog(c)
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	a.toastViewport(c, npOpen)
	a.syncWindows()
}

func (a *app) shortcuts(c *ui.Context) {
	// The side buttons of a mouse, the keys of keyboards that have them
	// and swipes between pages, and the keys of Music.
	c.OnShortcut(0, ui.KeyBack, a.back)
	c.OnShortcut(ui.Cmd, ui.KeyBracketLeft, a.back)
	c.OnShortcut(ui.Cmd, ui.KeyF, func() {
		a.nowPlaying = false
		a.searchBox.Focus(c)
	})
	if a.nowPlaying {
		c.OnShortcut(0, ui.KeyEscape, func() { a.nowPlaying = false })
		// ⌘ and a number choose Now Playing's tab of that place.
		if a.pl.Current() != nil {
			for i, t := range a.npTabs() {
				c.OnShortcut(ui.Cmd, ui.Key1+ui.Key(i), func() { a.choosePane(t.pane) })
			}
		}
	}
}

// root is the sidebar page the current drilldown started from.
func (a *app) root() route {
	if len(a.history) > 0 {
		return a.history[0]
	}
	return a.route
}

// switchRoot starts a fresh sidebar visit, dropping the secondary history
// and the scroll positions of the pages left behind.
func (a *app) switchRoot(r route) {
	a.nowPlaying, a.queueOpen = false, false
	if len(a.history) == 0 && a.route == r {
		a.show(r)
		return
	}
	a.history = nil
	clear(a.pageStates)
	a.pageStates = nil
	a.show(r)
}

// open drills into a page, remembering where it came from for the back
// button, and closes Now Playing over it.
func (a *app) open(r route) {
	a.nowPlaying = false
	a.queueOpen = false
	if r == a.route {
		return
	}
	a.history = append(a.history, a.route)
	a.show(r)
}

// show shows the page of r.
func (a *app) show(r route) {
	a.queueOpen = false
	if a.route.Page == pageSquare && r.Page != pageSquare {
		a.square.tagsOpen = false
	}
	a.pageDir = pageLevel(r) - pageLevel(a.route)
	// A tab of the page open is not another page: it changes in place, so
	// that the control chosen stays where the pointer left it.
	a.pageIn = r.Page != a.route.Page || r.ID != a.route.ID
	a.route = r
	if r.Page == pageSearch {
		a.query, a.searched = r.Query, r
	}
	a.prunePageStates()
	a.load(r)
}

// prunePageStates drops the scroll positions of pages that can no longer be
// reached by Back from the current visit.
func (a *app) prunePageStates() {
	if len(a.pageStates) == 0 {
		return
	}
	keep := make(map[route]struct{}, 1+len(a.history))
	keep[a.route] = struct{}{}
	for _, r := range a.history {
		keep[r] = struct{}{}
	}
	for r := range a.pageStates {
		if r.Page == pageSearch && a.root().Page == pageSearch && r.Query == a.searched.Query {
			continue
		}
		if _, ok := keep[r]; !ok {
			delete(a.pageStates, r)
		}
	}
}

// load loads what the page of r shows, unless it has.
func (a *app) load(r route) {
	switch r.Page {
	case pageHome:
		a.freshenHome()
	case pagePlaylist:
		a.loadPlaylist(r.ID, false)
		if r.Tab == 1 && a.isLikedPlaylist(r.ID) {
			a.loadLikedAlbums(false)
		}
	case pageSearch:
		a.loadSearch(r, false)
	case pageArtist:
		a.loadArtist(r.ID)
	case pageAlbum:
		a.loadAlbum(r.ID)
	case pageUser:
		a.loadUser(r.ID)
	case pagePodcast:
		a.loadPodcast(r.ID)
	case pagePodcasts:
		a.loadPodcastTab()
	case pagePurchased:
		a.loadPurchased(r.Tab, false)
	case pageRecent:
		a.loadRecent(false)
	case pageSettings:
		a.measureCache()
	case pageSquare:
		a.loadSquare()
	case pageLocalLiked, pageLocalPlaylist:
		// The local library is in memory already.
	}
}

// back goes to the page before, as the back button of a mouse does, or
// closes Now Playing, which covers the pages.
func (a *app) back() {
	if a.nowPlaying {
		a.nowPlaying = false
		return
	}
	if len(a.history) == 0 {
		return
	}
	r := a.history[len(a.history)-1]
	a.history[len(a.history)-1] = route{}
	a.history = a.history[:len(a.history)-1]
	a.show(r)
}

func (a *app) sidebar(c *ui.Context) {
	// Under the window buttons where they sit over the sidebar, as the
	// traffic lights do; elsewhere, as close to the top as to the sides.
	top := float32(14)
	if c.TitleBar().Left > 0 {
		top = topBar(c) + 4
	}
	// Where nothing in it takes the press, the sidebar moves the window, as
	// the title bar it reaches up into would.
	side := ui.Column(c).Fill().Padding(top, 14, 14, 14).Gap(4).DragWindow()
	glide := hoverGlide(c, side, a.sidebarColors(c).hoverFill, 8, 220*time.Millisecond, 0, 0)
	side.Children(func() {
		a.searchField(c)

		nav := ui.Scroll(c.Key("nav")).TrackScroll(&a.navScroll).Grow(1).Margin(0, -6).Padding(0, 6).Gap(4)
		allowHover := scrollHoverAllowed(c, nav, a.navScroll.Y)
		nav.Children(func() {
			a.navItem(c, iconHome, "首页", route{Page: pageHome}, allowHover, glide)
			a.navItem(c, iconRadio, "电台", route{Page: pageFM}, allowHover, glide)
			a.navItem(c, iconCharts, "排行榜", route{Page: pageCharts}, allowHover, glide)
			a.navItem(c, iconPurchased, "已购音乐", route{Page: pagePurchased, Tab: purchasedAlbums}, allowHover, glide)
			a.navItem(c, iconRecent, "最近播放", route{Page: pageRecent}, allowHover, glide)
			a.myPlaylists(c, "我的歌单", a.mine, true, &a.mineCollapsed, allowHover, glide, a.newPlaylist)
			a.myPlaylists(c, "收藏的歌单", a.saved, false, &a.savedCollapsed, allowHover, glide, a.newPlaylist)
			a.localPlaylistGroup(c, allowHover, glide)
		})
		if glide.Active() || glide.Anchor() {
			glide.SetClip(nav.LayoutBounds())
		}

		a.sidebarUpdateButton(c)
		a.navItem(c, iconSettings, "设置", route{Page: pageSettings}, true, glide)
		a.accountRow(c, glide)
	})
}

func (a *app) navItem(c *ui.Context, icon *ui.SVG, label string, r route, allowHover bool, glide *hoverGlideTarget) {
	p := a.pal
	selected := a.root().Page == r.Page && !a.nowPlaying
	b := ui.ButtonBase(c.Key(label)).Height(34).PaddingX(9).Gap(10).Radius(8).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label(label)
	glide.Row(b, selected, allowHover && b.Hovered())
	fg := a.styleSidebarItem(c, b, selected, allowHover)
	color := fg
	if selected {
		color = p.Accent
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(17, 17).TextColor(color)
		ui.Text(c, label).FontSize(13.5).FontWeight(500).TextColor(fg)
	})
	if b.Clicked() {
		if r.Page == pageSettings {
			a.openSettings()
		} else {
			a.switchRoot(r)
		}
	}
}

// styleSidebarItem gives navigation and playlists the same selection cue,
// distinct from hover across solid, Mica and Acrylic surfaces. The glide
// capsule shows the hover, so the row itself paints only its selection.
func (a *app) styleSidebarItem(c *ui.Context, b ui.Element, selected, allowHover bool) ui.Color {
	p := a.pal
	bg := ui.Transparent
	if selected {
		bg = a.sidebarColors(c).selectedBg
	}
	b.Selected(selected).Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))
	if selected {
		return p.Text
	}
	return sidebarForeground(b, p, p.Muted.Mix(p.Text, 0.22), allowHover)
}

type sidebarPalette struct {
	hoverFill     ui.Color
	selectedBg    ui.Color
	accountOpenBg ui.Color
	searchBg      ui.Color
	searchHoverBg ui.Color
	searchBorder  ui.Color
	searchFocusBg ui.Color
	divider       ui.Color
}

// sidebarColors returns material-aware neutral overlays for solid, Mica and
// Acrylic sidebars in both light and dark appearances.
func (a *app) sidebarColors(c *ui.Context) sidebarPalette {
	dark := a.pal.Dark
	vibrancy := a.settings.SidebarVibrancy()
	solid := vibrancy == mygo.VibrancyNone || !c.Vibrancy()
	acrylic := !solid && runtime.GOOS == "windows" && vibrancy == mygo.VibrancyAcrylic

	if !dark {
		switch {
		case solid:
			return sidebarPalette{
				hoverFill:     ink.Alpha(0.05),
				selectedBg:    ink.Alpha(0.095),
				accountOpenBg: ink.Alpha(0.065),
				searchBg:      paper.Alpha(0.82),
				searchHoverBg: paper.Alpha(0.92),
				searchBorder:  ink.Alpha(0.10),
				searchFocusBg: paper,
				divider:       ink.Alpha(0.08),
			}
		case acrylic:
			return sidebarPalette{
				hoverFill:     ink.Alpha(0.065),
				selectedBg:    ink.Alpha(0.11),
				accountOpenBg: ink.Alpha(0.075),
				searchBg:      ink.Alpha(0.04),
				searchHoverBg: ink.Alpha(0.065),
				searchBorder:  ui.Transparent,
				searchFocusBg: paper.Alpha(0.72),
				divider:       ink.Alpha(0.07),
			}
		default: // Mica and macOS translucent sidebar
			return sidebarPalette{
				hoverFill:     ink.Alpha(0.055),
				selectedBg:    ink.Alpha(0.10),
				accountOpenBg: ink.Alpha(0.07),
				searchBg:      paper.Alpha(0.74),
				searchHoverBg: paper.Alpha(0.88),
				searchBorder:  ink.Alpha(0.10),
				searchFocusBg: paper,
				divider:       ink.Alpha(0.07),
			}
		}
	}

	switch {
	case solid:
		return sidebarPalette{
			hoverFill:     paper.Alpha(0.065),
			selectedBg:    paper.Alpha(0.115),
			accountOpenBg: paper.Alpha(0.08),
			searchBg:      paper.Alpha(0.06),
			searchHoverBg: paper.Alpha(0.085),
			searchBorder:  paper.Alpha(0.09),
			searchFocusBg: neutral(true, 1),
			divider:       paper.Alpha(0.08),
		}
	case acrylic:
		return sidebarPalette{
			hoverFill:     paper.Alpha(0.075),
			selectedBg:    paper.Alpha(0.125),
			accountOpenBg: paper.Alpha(0.09),
			searchBg:      paper.Alpha(0.048),
			searchHoverBg: paper.Alpha(0.075),
			searchBorder:  ui.Transparent,
			searchFocusBg: neutral(true, 1).Alpha(0.60),
			divider:       paper.Alpha(0.075),
		}
	default: // Mica and macOS translucent sidebar
		return sidebarPalette{
			hoverFill:     paper.Alpha(0.07),
			selectedBg:    paper.Alpha(0.12),
			accountOpenBg: paper.Alpha(0.085),
			searchBg:      paper.Alpha(0.065),
			searchHoverBg: paper.Alpha(0.09),
			searchBorder:  paper.Alpha(0.09),
			searchFocusBg: neutral(true, 1).Alpha(0.72),
			divider:       paper.Alpha(0.075),
		}
	}
}

func (a *app) acrylicSidebar(c *ui.Context) bool {
	return runtime.GOOS == "windows" && a.settings.SidebarVibrancy() == mygo.VibrancyAcrylic && c.Vibrancy()
}

// insets returns the room the bars over a page take at its top and its
// bottom: pages pad their content by it, and scroll under the bars.
func (a *app) insets(c *ui.Context) (top, bottom float32) {
	top = topBar(c)
	if runtime.GOOS == "darwin" {
		// The edge reaches a little below the traffic lights' strip.
		top += topEdgePad
	}
	return top, playerBarHeight
}

// topEdgePad is the room the edge over a page leaves below the strip, on
// macOS.
const topEdgePad = 6

// buttonsHeight is the height of the window buttons off macOS, which fill
// the edge over a page.
const buttonsHeight = topBarHeight + topEdgePad

// topBar returns the height of the strip along the top of the window, as
// tall as the window buttons and the room above and below them, which
// what sits in it centers on.
func topBar(c *ui.Context) float32 {
	if runtime.GOOS != "darwin" {
		// The whole edge, which the buttons fill: what sits in the strip
		// centers on their glyphs.
		return buttonsHeight
	}
	return max(c.TitleBar().Height, topBarHeight)
}

// topBarHeight is the least height of the strip along the top.
const topBarHeight = 40

// startMark marks where a page's content starts, first in what scrolls:
// once it has moved up, content is under the bar at the top.
func (a *app) startMark(c *ui.Context) {
	b := ui.Box(c.Key("start-mark")).Height(0).Bounds()
	if b.W > 0 {
		top, _ := a.insets(c)
		a.underTop = b.Y < top+pageGap-0.5
	}
}

// endMark marks where a page's content ends, last in what scrolls: while it
// is below the top of the player, content is under the player.
func (a *app) endMark(c *ui.Context) {
	b := ui.Box(c.Key("end-mark")).Height(0).Bounds()
	if b.W > 0 {
		_, h := c.Size()
		_, bottom := a.insets(c)
		a.underBottom = b.Y > h-bottom+0.5
	}
}

// pageTop is the strip over the top of a page, frosting what scrolls under
// it as macOS 26's hard scroll edge does: it drags the window, and holds
// the back button once there is a page to go back to.
func (a *app) pageTop(c *ui.Context) {
	top, _ := a.insets(c)
	edge := ui.Box(c.Key("top-edge")).Absolute().Top(0).Left(0).Right(0).Height(top).DragWindow().
		Material(glass.ScrollEdge{Hard: true, Background: a.pal.Bg})
	edge.Opacity(edgeShown(edge, a.underTop))
	if len(a.history) > 0 {
		ui.Row(c).Absolute().Top(0).Left(20).Height(topBar(c)).AlignItems(ui.Center).Children(func() {
			if iconButton(c.Key("back"), iconBack, 18, a.pal.Muted, "返回").Clicked() {
				a.back()
			}
		})
	}
}

func (a *app) content(c *ui.Context) {
	// Pages mark where their content is, as they scroll.
	a.underTop, a.underBottom = false, false
	// Keyed by its route, the page before leaves as this one comes.
	page := ui.Box(c.Key(keyOf(a.route))).Absolute().Top(0).Left(0).Right(0).Bottom(0)
	a.pageMotion(c, page)
	page.Children(func() {
		switch a.route.Page {
		case pageHome:
			a.homePage(c)
		case pageDaily:
			a.dailyPage(c)
		case pageCharts:
			a.chartsPage(c)
		case pagePlaylist:
			a.playlistPage(c)
		case pageSearch:
			a.searchPage(c)
		case pageFM:
			a.fmPage(c)
		case pageArtist:
			a.artistPage(c)
		case pageAlbum:
			a.albumPage(c)
		case pageUser:
			a.userPage(c)
		case pagePodcast:
			a.podcastPage(c)
		case pagePodcasts:
			a.podcastsPage(c)
		case pagePurchased:
			a.purchasedPage(c)
		case pageRecent:
			a.recentPage(c)
		case pageSettings:
			a.settingsPage(c)
		case pageSongShelf:
			a.songShelfPage(c)
		case pageSquare:
			a.squarePage(c)
		case pageLocalLiked, pageLocalPlaylist:
			a.localPage(c)
		}
	})
}

// centered shows a message, with a retry button if retry is set: what a
// page shows in place of what failed to load.
func (a *app) centered(c *ui.Context, err string, retry func()) {
	top, bottom := a.insets(c)
	ui.Column(c).Grow(1).Padding(top, 0, bottom, 0).Center().Gap(12).Children(func() {
		ui.Text(c, err).TextColor(a.pal.Muted).FontSize(13)
		if retry != nil && ui.Button(c, "重试").Clicked() {
			retry()
		}
	})
}

// Loading what the pages show.

var (
	homeFeatured    = qqmusic.FeaturedPlaylists
	homeCharts      = qqmusic.Charts
	homeDaily       = qqmusic.DailySongs
	homeRecommended = qqmusic.RecommendedPlaylists
)

type homeLoad struct {
	gen              int
	at               time.Time
	pending          int
	cataloguePending int
	catalogueOK      bool
}

// answered applies one piece of the home page as its request comes back.
func (h *homeLoad) answered(a *app, apply func(), err error, catalogue bool) {
	if h.gen != a.homeGen {
		return
	}
	if err == nil {
		apply()
	}
	if catalogue {
		h.cataloguePending--
		h.catalogueOK = h.catalogueOK || err == nil
		if h.cataloguePending == 0 {
			if h.catalogueOK {
				a.homeAt = h.at
			} else if len(a.featured) == 0 && len(a.charts) == 0 {
				a.homeErr = "无法连接 QQ 音乐，请检查网络"
			}
		}
	}
	h.pending--
	a.homeSectionAnswered(h.pending, h.at)
}

// The midnight timer skips an active load. Catch up once when that batch finishes.
func (a *app) homeSectionAnswered(pending int, started time.Time) {
	a.homeLoading = pending > 0
	if pending == 0 && !started.IsZero() && dailyRenewed(started, time.Now()) {
		a.loadHome()
	}
}

func (a *app) loadHome() {
	if a.pl != nil && a.pl.Cache != nil {
		a.loadCachedHome()
		return
	}
	a.homeLoading, a.homeErr = true, ""
	a.homeGen++
	a.loadSongShelves()
	signedIn := a.profile != nil
	h := &homeLoad{gen: a.homeGen, at: time.Now(), pending: 3, cataloguePending: 2}
	if signedIn {
		h.pending++
	}
	featured, charts, daily, recommended := homeFeatured, homeCharts, homeDaily, homeRecommended
	go func() {
		lists, err := featured(30)
		a.post(func() { h.answered(a, func() { a.featured = lists }, err, true) })
	}()
	go func() {
		lists, err := charts()
		a.post(func() { h.answered(a, func() { a.charts = lists }, err, true) })
	}()
	go func() {
		songs, err := daily()
		a.post(func() { h.answered(a, func() { a.daily = songs }, err, false) })
	}()
	if signedIn {
		go func() {
			lists, err := recommended()
			a.post(func() { h.answered(a, func() { a.recPlaylists = lists }, err, false) })
		}()
	}
}

// freshenHome also catches up after the window has been asleep overnight.
func (a *app) freshenHome() {
	if !a.homeLoading && !a.homeAt.IsZero() && dailyRenewed(a.homeAt, time.Now()) {
		a.loadHome()
	}
}

// beijing is NetEase's time, without daylight saving.
var beijing = time.FixedZone("CST", 8*60*60)

func beijingMidnight(now time.Time) time.Time {
	y, m, d := now.In(beijing).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, beijing)
}

func dailyRenewed(loaded, now time.Time) bool {
	return loaded.Before(beijingMidnight(now))
}

// Keep the date with the songs while an overnight refresh is pending or offline.
func (a *app) dailyCardDate(now time.Time) time.Time {
	if len(a.daily) > 0 && !a.homeCache.dailyAt.IsZero() {
		return a.homeCache.dailyAt.In(beijing)
	}
	return now.In(beijing)
}

// A page left open across midnight receives no navigation or focus event.
func (a *app) watchDailyRollover() {
	if a.win == nil && a.postFn == nil {
		return
	}
	now := time.Now()
	wait := beijingMidnight(now).AddDate(0, 0, 1).Sub(now)
	if a.dailyRollTimer != nil {
		a.dailyRollTimer.Stop()
	}
	a.dailyRollTimer = time.AfterFunc(wait, func() {
		a.post(func() {
			a.watchDailyRollover()
			a.freshenHome()
		})
	})
}

func firstPlayable(tracks []qqmusic.Track) int {
	for i := range tracks {
		if tracks[i].Playable() {
			return i
		}
	}
	return 0
}
