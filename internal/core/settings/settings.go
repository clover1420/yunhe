// Package settings holds the listener's choices and where they are kept.
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
)

// Settings are the listener's choices, kept in settings.json in the user
// data directory.
type Settings struct {
	// QuitOnClose exits the app when the main window is closed; otherwise
	// it stays available from the tray or Dock.
	QuitOnClose bool `json:"quitOnClose"`
	// Notch shows the quick player around the notch: the listener turns
	// it on.
	Notch bool `json:"notch"`
	// DesktopLyrics enables the independent floating lyrics panel.
	DesktopLyrics         bool    `json:"desktopLyrics"`
	DesktopLyricsLocked   bool    `json:"desktopLyricsLocked"`
	DesktopLyricsFontSize float32 `json:"desktopLyricsFontSize,omitempty"`
	// DesktopLyricsDoubleLine previews the next sentence for Chinese lyrics.
	DesktopLyricsDoubleLine bool `json:"desktopLyricsDoubleLine,omitempty"`
	// DesktopLyricsColor is the original lyric color; empty keeps the white palette.
	DesktopLyricsColor string `json:"desktopLyricsColor,omitempty"`
	// TaskbarLyrics embeds a separate compact lyric view in the Windows taskbar.
	TaskbarLyrics bool `json:"taskbarLyrics,omitempty"`
	// TaskbarLyricsHideCover hides the album artwork beside taskbar lyrics.
	TaskbarLyricsHideCover bool `json:"taskbarLyricsHideCover,omitempty"`
	// TaskbarLyricsMaterial selects white or acrylic (also when empty) for the song panel.
	TaskbarLyricsMaterial string `json:"taskbarLyricsMaterial,omitempty"`
	// LyricsMode keeps the preferred location independently of its enabled state.
	LyricsMode string `json:"lyricsMode,omitempty"`
	// NotchActivity shows the cover and the music's levels beside the
	// notch while music plays, which hides the menu bar there.
	NotchActivity bool `json:"notchActivity"`
	// NotchVirtual keeps a notch of the app's own showing at the top of a
	// display without one; else it shows only while the pointer asks.
	NotchVirtual bool `json:"notchVirtual"`
	// NotchGreeted says the notch showed itself, once, as the first song
	// played (greet).
	NotchGreeted bool `json:"notchGreeted"`
	// Quality is the level of the streams: standard, higher, exhigh,
	// lossless or hires.
	Quality string `json:"quality"`
	// Appearance is light, dark, or system to follow the system.
	Appearance string `json:"appearance"`
	// SidebarMaterial selects solid or the platform's available translucent materials.
	SidebarMaterial string `json:"sidebarMaterial,omitempty"`
	// AccentCover takes the accent from the cover playing, else Accent's color.
	AccentCover bool `json:"accentCover"`
	// Accent names the accent color chosen for when the cover is not followed;
	// empty is the app's red.
	Accent string `json:"accent,omitempty"`
	// Smoke makes the progress bars comets trailing smoke as music plays,
	// for a few percent of a core: the listener turns it on.
	Smoke bool `json:"smoke"`
	// ProgressEffect selects the progress bar's look. Empty keeps the old
	// Smoke choice when reading settings saved before the effect selector.
	ProgressEffect string `json:"progressEffect,omitempty"`
	// LyricsStage shows lyrics on the stage, Folia's style, in Now
	// Playing, rather than scrolling.
	LyricsStage bool `json:"lyricsStage"`
	// LyricsFontSize is the size the scrolling lyrics are set in; zero keeps
	// the original size.
	LyricsFontSize float64 `json:"lyricsFontSize,omitempty"`
	// LyricsFont is the lyric font family; empty follows the app's default.
	LyricsFont string `json:"lyricsFont,omitempty"`
	// LyricsAlign is how the scrolling lyrics align in Now Playing: "center",
	// or empty for their start.
	LyricsAlign string `json:"lyricsAlign,omitempty"`
	// NoLyricsBlur keeps Now Playing's scrolling lyrics sharp, rather than
	// blurring the lines other than the one sung as they get farther.
	NoLyricsBlur bool `json:"noLyricsBlur,omitempty"`
	// StageStyle is how the stage sets its lyrics (stageStyles): empty for
	// Folia's classic, or the id of another of its visualizers.
	StageStyle string `json:"stageStyle,omitempty"`
	// StageSparks throws sparks off each word on the stage as it is sung,
	// whatever its style.
	StageSparks bool `json:"stageSparks,omitempty"`
	// Volume is where the volume was left, from 0 to 1.
	Volume float64 `json:"volume"`
	// PlaybackFade smooths pause, resume and application shutdown.
	PlaybackFade bool `json:"playbackFade"`
	// Normalize is the old volume-balance switch, kept so installs saved
	// before the mode selector can still be read.
	Normalize bool `json:"volumeBalance"`
	// VolumeBalance selects how far QQ's measured loudness is lifted.
	VolumeBalance string `json:"volumeBalanceMode,omitempty"`
	// HotComments shows a song's hot comments in its quiet parts, in
	// place of the lyrics (quietComment): the listener turns it on.
	HotComments bool `json:"hotComments"`
	// Fog is the old backdrop switch, kept for settings saved before the selector.
	Fog bool `json:"fog"`
	// BackdropStyle selects how Now Playing paints the cover behind it.
	BackdropStyle string `json:"backdropStyle,omitempty"`
	// AppIcon is where the app's icon shows on macOS (appIcons); elsewhere
	// it is always in the notification area.
	AppIcon string `json:"appIcon"`
	// Captions writes down episodes as they play, for their captions,
	// once the listener has downloaded the model.
	Captions bool `json:"captions"`
	// CacheMB is how many megabytes the songs kept on disk may take; 0
	// keeps none.
	CacheMB int `json:"cacheMB"`
	// CacheDir is the chosen parent of the dedicated Yunhe song cache;
	// empty uses the platform's cache directory.
	CacheDir string `json:"cacheDir,omitempty"`
	// PendingCacheDir is migrated and applied before playback on the next launch.
	// A pointer to an empty string means restore the platform's default.
	PendingCacheDir *string `json:"pendingCacheDir,omitempty"`
	// SearchHistory keeps submitted keywords, most recent first.
	SearchHistory []string `json:"searchHistory,omitempty"`
	// NeteaseSearch shows NetEase's songs beside QQ Music's on the search page.
	NeteaseSearch    bool      `json:"neteaseSearch,omitempty"`
	AutoCheckUpdates *bool     `json:"autoCheckUpdates,omitempty"`
	LastUpdateCheck  time.Time `json:"lastUpdateCheck,omitempty"`

	// LiquidGlass floats the player bar as a capsule of glass.
	LiquidGlass bool `json:"liquidGlass"`
	// GlassClear is how clear the glass of the player bar is, from 0 to 1,
	// and GlassBend how far it bends what shows through.
	GlassClear float64 `json:"glassClear"`
	GlassBend  float64 `json:"glassBend"`
	// GlassPanels makes menus, popovers, dialogs and panels frosted glass.
	GlassPanels bool `json:"glassPanels"`

	// Font is the font the app is read in (uiFonts); empty for the default.
	Font string `json:"font,omitempty"`

	// NpLight lights the line sung in Now Playing, and GlowLevel how far the
	// listener has turned that light up, 0.5 as it was tuned.
	NpLight   bool    `json:"npLight"`
	GlowLevel float64 `json:"glowLevel"`
	// NpCalm fades Now Playing's controls while it is left alone.
	NpCalm bool `json:"npCalm"`

	// CoverQuality is the size of the cover Now Playing shows: empty for the
	// cover itself, else the thumbnail size in pixels.
	CoverQuality string `json:"coverQuality,omitempty"`

	// Path is where they were loaded from, and are saved to.
	Path string `json:"-"`
}

// Default returns the choices of a first launch.
func Default() Settings {
	return Settings{NotchActivity: true, Quality: "exhigh", Appearance: "system", SidebarMaterial: "acrylic", LiquidGlass: true, GlassClear: 0.6, GlassBend: 0.3, GlassPanels: true, NpLight: true, NpCalm: true, GlowLevel: 0.5, Volume: 0.8, PlaybackFade: true, Normalize: true, AppIcon: "dock-and-menubar", CacheMB: 2048, Captions: true}
}

const (
	VolumeBalanceOff      = "off"
	VolumeBalanceQuiet    = "quiet"
	VolumeBalanceStandard = "standard"
	VolumeBalanceHigh     = "high"
)

// VolumeBalanceMode returns the volume balance mode chosen.
func (s Settings) VolumeBalanceMode() string {
	switch s.VolumeBalance {
	case VolumeBalanceOff, VolumeBalanceQuiet, VolumeBalanceStandard, VolumeBalanceHigh:
		return s.VolumeBalance
	}
	if s.Normalize {
		return VolumeBalanceStandard
	}
	return VolumeBalanceOff
}

// SetVolumeBalance chooses a volume balance mode.
func (s *Settings) SetVolumeBalance(mode string) {
	s.VolumeBalance = mode
	s.Normalize = mode != VolumeBalanceOff
}

const (
	ProgressStandard = "standard"
	ProgressSmoke    = "smoke"
	ProgressSquiggly = "squiggly"
)

// ProgressEffectMode returns the progress bar's look chosen.
func (s Settings) ProgressEffectMode() string {
	switch s.ProgressEffect {
	case ProgressStandard, ProgressSmoke, ProgressSquiggly:
		return s.ProgressEffect
	}
	if s.Smoke {
		return ProgressSmoke
	}
	return ProgressStandard
}

// SetProgressEffect chooses the progress bar's look.
func (s *Settings) SetProgressEffect(effect string) {
	s.ProgressEffect = effect
	s.Smoke = effect == ProgressSmoke
}

const (
	BackdropFrosted = "frosted"
	BackdropFlow    = "flow"
	BackdropFog     = "fog"
)

// BackdropStyleMode returns the backdrop style chosen, Fog being the old
// switch that only chose the fog.
func (s Settings) BackdropStyleMode() string {
	switch s.BackdropStyle {
	case BackdropFrosted, BackdropFlow, BackdropFog:
		return s.BackdropStyle
	}
	if s.Fog {
		return BackdropFog
	}
	return BackdropFrosted
}

// SetBackdropStyle chooses how Now Playing paints the cover behind it.
func (s *Settings) SetBackdropStyle(style string) {
	s.BackdropStyle = style
	s.Fog = style == BackdropFog
}

// Path returns where the settings are kept.
func Path() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// AutoCheckUpdatesEnabled reports whether the app checks for updates on its
// own; it does unless the listener turned that off.
func (s Settings) AutoCheckUpdatesEnabled() bool {
	return s.AutoCheckUpdates == nil || *s.AutoCheckUpdates
}

// readLegacyUpdateSettings takes the choices and the last check the update
// plugin kept beside the settings, before the updater moved in.
func (s *Settings) readLegacyUpdateSettings() {
	if s.Path == "" || (s.AutoCheckUpdates != nil && !s.LastUpdateCheck.IsZero()) {
		return
	}
	var legacy struct {
		AutomaticChecks *bool     `json:"automaticChecks"`
		LastCheck       time.Time `json:"lastCheck"`
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(s.Path), "updater.json"))
	if err != nil || json.Unmarshal(data, &legacy) != nil {
		return
	}
	if s.AutoCheckUpdates == nil {
		s.AutoCheckUpdates = legacy.AutomaticChecks
	}
	if s.LastUpdateCheck.IsZero() {
		s.LastUpdateCheck = legacy.LastCheck
	}
}

// Load reads the settings, or returns the defaults.
func Load() Settings {
	s := Default()
	if path, err := Path(); err == nil {
		if b, err := os.ReadFile(path); err == nil {
			json.Unmarshal(b, &s)
		}
		s.Path = path
		s.readLegacyUpdateSettings()
	}
	return s
}

// Save keeps the settings where they were loaded from; defaults that were
// never loaded, as in tests, are not saved.
func (s Settings) Save() error {
	path := s.Path
	if path == "" {
		return nil
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "settings-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// CenterLyrics reports whether Now Playing's scrolling lyrics are centered.
func (s Settings) CenterLyrics() bool { return s.LyricsAlign == "center" }

// BlurLyrics reports whether the lyrics other than the one sung blur.
func (s Settings) BlurLyrics() bool { return !s.NoLyricsBlur }

// ShowTaskbarLyricsCover reports whether taskbar lyrics show the album artwork.
func (s Settings) ShowTaskbarLyricsCover() bool {
	return !s.TaskbarLyricsHideCover
}

// SidebarVibrancy keeps the Windows material choice across launches while
// preserving the platform's sidebar material elsewhere.
func (s Settings) SidebarVibrancy() mygo.Vibrancy {
	if s.SidebarMaterial == "solid" && (runtime.GOOS == "windows" || runtime.GOOS == "darwin") {
		return mygo.VibrancyNone
	}
	if runtime.GOOS != "windows" {
		return mygo.VibrancySidebar
	}
	switch s.SidebarMaterial {
	case "mica":
		return mygo.VibrancyMica
	default:
		return mygo.VibrancyAcrylic
	}
}

// ApplyAppearance makes the windows light, dark, or follow the system.
func (s Settings) ApplyAppearance() {
	switch s.Appearance {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}
