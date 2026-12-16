package app

import (
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"lilt/internal/core/library"
	"lilt/internal/core/navigation"
	"lilt/internal/core/session"
	"lilt/internal/media/player"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/features/nowplaying"
)

type pageKind = navigation.Page
type route = navigation.Route

const (
	pageHome          pageKind = navigation.Home
	pageDaily                  = navigation.Daily
	pageCharts                 = navigation.Charts
	pagePlaylist               = navigation.Playlist
	pageSearch                 = navigation.Search
	pageFM                     = navigation.FM
	pageArtist                 = navigation.Artist
	pageAlbum                  = navigation.Album
	pageUser                   = navigation.User
	pagePodcast                = navigation.Podcast
	pagePodcasts               = navigation.Podcasts
	pagePurchased              = navigation.Purchased
	pageRecent                 = navigation.Recent
	pageSettings               = navigation.Settings
	pageSongShelf              = navigation.SongShelf
	pageSquare                 = navigation.Square
	pageLocalLiked             = navigation.LocalLiked
	pageLocalPlaylist          = navigation.LocalPlaylist
)

// pageScrollState belongs to one route; MyGo's list and scroll state keep stable identities.
type pageScrollState struct {
	tracks        listScrollState
	neteaseTracks listScrollState
	scroll        ui.ScrollState
}

func (a *app) pageState() *pageScrollState {
	if a.pageStates == nil {
		a.pageStates = make(map[route]*pageScrollState)
	}
	state := a.pageStates[a.route]
	if state == nil {
		state = &pageScrollState{}
		a.pageStates[a.route] = state
	}
	return state
}

// app is the state both windows show. Everything in it is read and changed
// on the main thread: by the views, and by goroutines through post.
type app struct {
	win           *mygo.Window
	notch         *notch
	desktopLyrics *desktopLyrics
	taskbarLyrics *taskbarLyrics
	thumbnailBar  thumbnailBar
	tray          *mygo.Tray // the icon in the menu bar or notification area, while it shows
	art           *artCache
	pl            *player.Player
	pal           palette

	route    route
	history  []route
	pageDir  int       // the way the page last changed: 1 in, -1 back, 0 across
	pageIn   bool      // whether the page changed at all, rather than a tab of it
	splashed bool      // the record has come in, as the app started
	splashAt time.Time // when it started to

	profile                           *qqmusic.Profile
	neProfile                         *qqmusic.Profile // who is signed in to NetEase
	neLogin                           neteaseLoginState
	mine, saved                       []qqmusic.Playlist // the listener's playlists: made, and saved
	neMine, neSaved                   []qqmusic.Playlist // the same on NetEase, with negative IDs
	neMineCollapsed, neSavedCollapsed bool
	recPlaylists                      []qqmusic.Playlist // playlists picked for the listener by the home feed
	songShelves                       *songShelfData
	shelfPagers                       map[*qqmusic.SongShelf]*songShelfPager
	login                             loginState
	signOutOpen                       bool // the sign-out confirmation shows
	accountRestore                    accountRestoreState
	accountOpen                       bool           // the dropdown of the account row shows
	naming                            nameDialog     // the name of a playlist asked for
	deleting                          deleteDialog   // whether to delete a playlist, asked
	liked                             map[int64]bool // the songs the listener likes, of every source
	likedQQ                           map[int64]bool // QQ Music's likes
	likedNE                           map[int64]bool // NetEase's likes, with their IDs negative
	localLiked                        map[int64]bool // the local library's likes
	localOnly                         map[int64]bool // likes the platforms were not asked about
	local                             library.Data   // the local likes and playlists on this device
	localCollapsed                    bool           // whether the sidebar hides the local playlists
	localEdit                         localEditState // the local playlist being named or deleted
	likeGen                           map[int64]int
	favCounts                         map[int64]string // how many listeners like a song, as QQ shows it
	favAsked                          map[int64]bool
	likedAlbums                       *likedAlbumData
	likedScroll                       likedScrollState
	toast                             string   // a message to show once
	picked                            pickedUp // the song a login picked up, waiting to play

	// The episodes the listener likes, and doesn't, as far as NetEase has
	// answered, and those asked about: see ui_like.go.
	likedPrograms, askedPrograms map[int64]bool
	programLikeGen               map[int64]int

	daily         []qqmusic.Track
	dailySpin     spinState          // the record on the daily card
	dailyBars     barState           // the bars on its play button
	dailyBackdrop dailyBackdropCache // cached shader backdrop for the home daily card
	featured      []qqmusic.Playlist
	charts        []qqmusic.Playlist
	homeErr       string
	homeLoading   bool
	homeGen       int       // the home request the answers belong to
	homeAt        time.Time // when what the home page shows was asked for
	homeCache     homeCacheState
	homeWriter    homeCacheWriter
	square        squareState

	playlists       map[int64]*qqmusic.Playlist
	playlistLRU     []int64
	plSynced        map[int64]bool
	plSyncedAt      map[int64]time.Time
	plStale         map[int64]bool
	refreshingPl    map[int64]bool
	plGen           map[int64]int
	plEpoch         int
	playAfterPl     map[int64]bool
	playTokenPl     map[int64]func() bool // latest queued selection for async playlist loads
	loadingPl       map[int64]bool
	plErr           map[int64]string
	likedCoverAsked map[int64]bool // liked playlists asked for a first-song cover
	postFn          func(func())   // test hook for main-thread callbacks without a window
	artists         map[int64]*artistData
	artistTab       int // what an artist's page lists: artistHot, artistLatest, artistAlbums or artistEvents
	albums          map[int64]*albumData
	users           map[int64]*userData
	podcasts        map[int64]*podcastData
	podcastTab      *podcastTab // the podcasts tab's lists
	purchased       [2]*purchasedData
	purchasedScroll [2]listScrollState
	purchasedEpoch  int
	purchasedWrites [2]purchasedCacheWriter
	recent          *recentData
	recentScroll    listScrollState
	recentPlayID    int64 // the track starting last reported to recent plays
	// Each page keeps its place when navigating or while Now Playing covers it.
	pageStates map[route]*pageScrollState
	navScroll  ui.ScrollState

	mineCollapsed, savedCollapsed bool

	query         string
	searchBox     ui.Handle
	historyScroll ui.ScrollState
	searches      map[route]*searchData // the results of each search, by its page
	searched      route                 // the search last shown, which the sidebar goes back to
	netSearchOn   bool                  // whether searches included NetEase's column
	suggestions   suggestState          // what the search field's query may be after

	nowPlaying        bool
	npOpen            bool                       // Now Playing as it last showed: open or not
	npMotion          appui.NowPlayingTransition // how it grows out of the player bar's cover
	npPane            int                        // paneLyrics, paneQueue, paneStage, paneComments, paneProgram or paneCaptions
	npPaneTop         float32                    // how far the cover beside the pane starts below its top
	npCalm            nowplaying.CalmState       // Now Playing as it is left alone and folds its controls
	lyricScroll       ui.ScrollState
	lyricGlide        lyricGlide
	lyricAt           int
	lyricTrack        int64
	lyricSize         float32   // size used for the preceding lyrics layout
	lyricSizeAt       time.Time // frame in which the lyrics changed size
	lyricFont         string    // family used for the preceding lyrics layout
	lyricBrowse       bool      // the listener scrolled the lyrics away to read on
	lyricResume       bool      // the lyrics were hidden, and follow again once shown
	lyricResumeAt     time.Time
	queueList         ui.ListState
	queueAt           int // the row of the queue pane last scrolled to, -1 while it is hidden
	comments          commentState
	stageStyleOpen    bool // the stage's effect menu shows
	lyricsSizeOpen    bool // the scrolling lyrics' size popover shows
	lyricsSizeDirty   bool // lyric size changed while dragging and awaits release to save
	lyricsSizeTrigger ui.Handle

	queueOpen    bool // the player bar's floating queue shows
	queuePopup   ui.ListState
	queuePopupAt int // the floating queue's last followed row, reset when opened

	fmMode        int    // the FM mode chosen, in fmModes
	radioStarting string // the radio asked for its first songs, or ""

	scrub      float64
	scrubbing  bool
	volume     float64
	volumeOpen bool // the volume popover of the player bar shows
	mutedFrom  float64

	rowBars barState
	// underTop and underBottom say whether the page has content under its
	// bars, which show their scroll edges then.
	underTop, underBottom bool
	barScrub              scrubState
	npScrub               scrubState
	glowColor             ui.Color                 // the color of Now Playing's glow, from the cover's
	backdropCache         backdropCache            // the backdrop of Now Playing, as last painted
	npArt                 *artwork                 // the cover whose colors Now Playing shows
	coverArt              *artwork                 // the cover whose color accents the whole app
	npCoverState          coverState               // the cover of Now Playing, as it is tilted and flicked
	wallState             wallState                // the wall of the queue's covers, as it is dragged
	quiet                 quietState               // the quiet parts of the song playing, for its hot comments
	captions              captionState             // the episode playing's captions, and the model that writes them
	an                    nowplaying.AnalysisState // the analysis pane, as the music plays
	anScrub               scrubState               // the analysis pane's progress bar
	sig                   playerSig
	quitting              bool

	settings                      settings
	settingsPane                  ui.Handle
	settingsDirty                 bool // a slider of the settings is held, its value not yet kept
	settingsOpen                  bool // the settings show over the window
	settingsTab                   int  // the destination of the settings showing
	settingsScroll                [4]ui.ScrollState
	fontsLoaded                   map[string]bool // the font files registered, by id
	fontList                      []uiFont        // the fonts this computer can show
	cacheUsed                     int64           // the bytes the song cache takes, -1 until measured
	cacheDirError                 string          // a directory selection that could not be applied
	cacheMoving                   bool            // startup migration finishes before playback is restored
	cacheMoveDone, cacheMoveTotal int64
	update                        appUpdate

	dailyRollTimer *time.Timer // wakes the home page at Beijing midnight
	restored       bool        // playback picked up where it was left
	sessionWrites  session.Writer
	sessionDue     bool // a save of the session is due
}

// post runs fn on the main thread and redraws both windows. Without a
// window, as in tests, it drops fn.
func (a *app) post(fn func()) {
	if a.postFn != nil {
		a.postFn(fn)
		return
	}
	if a.win == nil {
		return
	}
	a.win.Update(func() {
		fn()
		a.redraw()
	})
}

func (a *app) redraw() {
	if a.win != nil {
		invalidateWindow(a.win)
	}
	if a.notch != nil && a.notch.Win != nil {
		invalidateWindow(a.notch.Win)
	}
	if d := a.desktopLyrics; d != nil && d.Win != nil && a.settings.DesktopLyrics {
		invalidateWindow(d.Win)
	}
	if d := a.taskbarLyrics; d != nil && d.Win != nil && d.Visible && a.settings.TaskbarLyrics {
		invalidateWindow(d.Win)
		if d.CoverWin != nil {
			invalidateWindow(d.CoverWin)
		}
	}
	if d := a.taskbarLyrics; d != nil && d.Controls != nil && d.ControlsOpen {
		invalidateWindow(d.Controls)
	}
}

var invalidateWindow = (*mygo.Window).Invalidate

// Remember following before a hidden window can discard its scroll layout.
func (a *app) suspendMainWindow() {
	if !a.lyricBrowse {
		a.lyricResume = true
	}
}

// resumeMainWindow rebuilds playback UI from the audio clock instead of
// presenting the frame cached before minimization. Focus is also a resume
// signal: Wayland does not consistently report iconified/restored states.
func (a *app) resumeMainWindow() {
	if a.win != nil {
		if !a.lyricBrowse {
			a.lyricResume = true
		}
		invalidateWindow(a.win)
	}
}

// playerChanged keeps every window in sync, including seeks while paused.
func (a *app) playerChanged() {
	a.syncThumbnailBar()
	if a.desktopLyrics != nil {
		a.desktopLyrics.Revision++
	}
	if a.taskbarLyrics != nil {
		a.taskbarLyrics.Revision++
		a.taskbarLyrics.SyncCoverWindow()
	}
	a.keepSession()
	a.syncCaptions()
	a.redraw()
}

// shotHook, when set, drives the app to check its design.
var shotHook func(a *app)

func (a *app) showMain() {
	if a.win != nil {
		if a.win.IsMinimized() {
			a.win.Restore()
		}
		a.win.Show()
		a.win.Focus()
		// From the menu bar alone the app may be inactive.
		mygo.App.Focus()
	}
}

// canHideOnClose requires a way to bring the hidden main window back.
func (a *app) canHideOnClose() bool {
	return runtime.GOOS == "darwin" || a.tray != nil
}

// Breeze can clip KDE's window decoration SVGs when GTK uses the theme's
// fixed background size. Fit the images within MyGo's native buttons,
// keeping the theme's icons and states as well as GTK's window actions.
const linuxWindowButtonsCSS = `headerbar.mygo-window-controls button.titlebutton {
	background-size: contain;
}`

// Run runs the app until it quits.
func Run() error {
	// Starting the app again, as from its shortcut while it plays from the
	// tray, hands the launch over to the instance already running, which
	// opens its window again, instead of running a second app beside it.
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	// MyGo loads this sheet when GTK starts and reports any parse error.
	mygo.Theme.SetGTKCSS(linuxWindowButtonsCSS)
	moveOldData()
	useInstallData()
	useUpdateMirrors()
	a := &app{
		homeLoading: true,
		playlists:   map[int64]*qqmusic.Playlist{},
		loadingPl:   map[int64]bool{},
		plErr:       map[int64]string{},

		likedCoverAsked: map[int64]bool{},
		artists:         map[int64]*artistData{},
		albums:          map[int64]*albumData{},
		users:           map[int64]*userData{},
		podcasts:        map[int64]*podcastData{},
		podcastTab:      &podcastTab{},
		searches:        map[route]*searchData{},
		lyricAt:         -1,
		queueAt:         -1,
		cacheUsed:       -1,
	}
	mygo.App.SetLanguages(appLanguage)
	mygo.App.WhenReady(func() {
		a.settings = loadSettings()
		a.netSearchOn = a.settings.NeteaseSearch
		a.loadLocalLibrary()
		a.restoreNeteaseSession()
		a.startUpdateChecks()
		a.settings.ApplyAppearance()
		a.loadFont()
		a.npPane = a.lyricsPaneChosen()
		// Before the window: on Windows it lays out its content as it is
		// made, and the view asks the player what plays.
		a.art = newArtCache(a.post)
		a.pl = player.New(a.post)
		a.pl.Quality = func() string { return a.settings.Quality }
		a.pl.Normalize = func() string { return a.settings.VolumeBalanceMode() }
		a.pl.PlaybackFade = func() bool { return a.settings.PlaybackFade }
		a.pl.Cache = newSongCache(a.settings)
		a.art.SetDiskCache(a.pl.Cache)
		a.cacheMoving = a.settings.PendingCacheDir != nil
		a.pl.Changed = a.playerChanged
		a.pl.Started = a.reportRecentPlay
		a.initCaptions()
		a.volume = a.settings.Volume
		a.pl.SetVolume(a.volume)
		vibrancy := a.settings.SidebarVibrancy()
		solidSidebar := runtime.GOOS == "windows" && vibrancy == mygo.VibrancyNone
		if solidSidebar {
			// Windows needs material support at creation to switch back to a backdrop later.
			vibrancy = mygo.VibrancyAcrylic
		}
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:         mygo.App.Name(),
			Width:         1180,
			Height:        780,
			MinWidth:      880,
			MinHeight:     580,
			StateKey:      "main",
			TitleBarStyle: mygo.TitleBarHidden,
			// As tall as the edge over a page (Linux, Windows).
			TitleBarHeight: buttonsHeight,
			// Inset from the corner, within the sidebar, as macOS 26's
			// apps with a sidebar place them.
			TrafficLightPosition: &mygo.Point{X: 20, Y: 20},
			Vibrancy:             vibrancy,
			Hidden:               solidSidebar,
			BackgroundColor:      "light-dark(#ffffff, #141416)",
			Content:              ui.View(a.view),
		})
		if runtime.GOOS == "windows" {
			a.thumbnailBar.set = a.win.SetThumbBar
			a.thumbnailBar.dark = taskbarUsesDarkTheme
			a.thumbnailBar.offTheme = mygo.Theme.OnUpdated(a.syncThumbnailBar)
			a.syncThumbnailBar()
		}
		if solidSidebar {
			a.win.SetVibrancy(mygo.VibrancyNone)
			a.win.OnReadyToShow(a.win.Show)
		}
		a.setMenu()
		if a.cacheMoving {
			a.startCacheMigration()
		} else {
			a.boot()
		}
		// The notch player is macOS's, over its menu bar: elsewhere it would
		// hang at the top of the screen as a black box.
		if runtime.GOOS == "darwin" {
			a.notch = newNotch(a)
		}
		// From the menu bar alone, the Dock icon shows while the window
		// does.
		a.syncDock()
		a.win.OnShow(a.syncDock)
		a.win.OnShow(a.resumeMainWindow)
		a.win.OnHide(a.syncDock)
		a.win.OnHide(a.suspendMainWindow)
		a.win.OnMinimize(a.suspendMainWindow)
		a.win.OnRestore(a.resumeMainWindow)
		// Shown or switched to the morning after, it shows the new day's.
		a.win.OnFocus(func() {
			a.freshenHome()
			a.resumeMainWindow()
		})
		a.applyTray()
		a.syncDesktopLyrics()
		a.syncTaskbarLyrics()
		if shotHook != nil {
			shotHook(a)
		}
		// Closing the window follows the listener's choice. Without a tray
		// or Dock to bring it back, closing it always quits.
		a.win.OnClose(func(e *mygo.CloseEvent) {
			a.mainWindowClose(e, a.win.Hide, mygo.App.Quit)
		})
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.quitting = true
		if a.thumbnailBar.offTheme != nil {
			a.thumbnailBar.offTheme()
			a.thumbnailBar.offTheme = nil
		}
		if a.desktopLyrics != nil {
			a.desktopLyrics.Destroy()
		}
		if a.taskbarLyrics != nil {
			a.taskbarLyrics.Destroy()
		}
		a.settings.Volume = a.volume
		a.settings.Save()
		a.saveSession()
		if write := a.transcriptWrite(); write != nil {
			write()
		}
	})
	// Windows leaves an icon in the notification area after its app until
	// the pointer passes over it.
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.tray != nil {
			a.tray.Destroy()
		}
	})
	mygo.App.OnWindowAllClosed(func() {})
	// The event loop has stopped: no UI callbacks can start another track.
	// This also runs before an updater relaunch releases the process.
	mygo.App.OnQuit(a.finishAudio)
	// The Dock icon's click, and the launch another instance handed over
	// above, as the shortcut's while the window hides in the tray.
	mygo.App.OnActivate(func(bool) { a.showMain() })
	mygo.App.OnSecondInstance(func([]string, string) { a.showMain() })
	return mygo.App.Run()
}
