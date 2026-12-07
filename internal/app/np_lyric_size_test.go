package app

import (
	"encoding/json"
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/media/lyrics"
)

func lyricSizeTestApp() *app {
	a := playerHoverApp()
	// These tests read the lyrics' place across many frames; calming would
	// fold the column under them.
	a.settings.NpCalm = false
	a.pl.SetLyrics(lyrics.Build("[00:01.00]还没好好地感受\n[00:20.00]雪花绽放的气候\n[00:40.00]我们一起颤抖会更明白什么是温柔", "[00:01.00]Before we could feel it all\n[00:20.00]The season when snowflakes bloom\n[00:40.00]We shiver together and begin to understand what tenderness means", ""))
	a.comments = commentState{track: a.pl.Current().ID, loaded: true}
	a.nowPlaying, a.npPane = true, paneLyrics
	return a
}

func lyricSizeTester(a *app, w, h int) *ui.Tester {
	tt := ui.NewTesterWith(a.view, w, h, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Move(float32(w)/2, float32(h)/2)
	tt.Advance(time.Second)
	tt.Frame()
	return tt
}

// The size buttons resize the lyrics at once, persist the choice, and leave playback alone.
func TestNowPlayingLyricSizeInput(t *testing.T) {
	a := lyricSizeTestApp()
	a.settings.Path = filepath.Join(t.TempDir(), "settings.json")
	tt := lyricSizeTester(a, 1200, 800)
	before, ok := tt.Find("雪花绽放的气候")
	if !ok {
		t.Fatal("cannot target the current lyric")
	}
	if err := tt.Click("歌词字号"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("歌词字号增大"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("歌词字号增大"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	size := lyricsFontSize(&a.settings)
	if size != 36 {
		t.Fatalf("two steps up set the size to %v, want 36", size)
	}
	after, ok := tt.Find("雪花绽放的气候")
	if !ok || after.H <= before.H {
		t.Fatalf("changing the size did not enlarge the current lyric: before=%v after=%v found=%v", before, after, ok)
	}
	data, err := os.ReadFile(a.settings.Path)
	if err != nil {
		t.Fatal(err)
	}
	var restored settings
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if lyricsFontSize(&restored) != size {
		t.Fatalf("saved lyric size is %v, want %v", lyricsFontSize(&restored), size)
	}
	// Reopening with the saved settings shows the percentage they stand for.
	b := lyricSizeTestApp()
	b.settings = restored
	bt := lyricSizeTester(b, 1200, 800)
	if err := bt.Click("歌词字号"); err != nil {
		t.Fatal(err)
	}
	if !bt.HasText("120%") {
		t.Fatal("the buttons did not show the saved size")
	}
	if err := tt.Click("歌词字号减小"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := lyricsFontSize(&a.settings); got != 33 {
		t.Fatalf("one step down set the size to %v, want 33", got)
	}
	if err := tt.Click("恢复歌词字号"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if lyricsFontSize(&a.settings) != 30 {
		t.Fatalf("restoring the default left size at %v", lyricsFontSize(&a.settings))
	}
	data, err = os.ReadFile(a.settings.Path)
	if err != nil {
		t.Fatal(err)
	}
	restored = settings{}
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if lyricsFontSize(&restored) != 30 {
		t.Fatalf("restoring the default did not persist: %v", lyricsFontSize(&restored))
	}
	if a.pl.Playing() || a.pl.Position() != 24*time.Second || a.npPane != paneLyrics || !a.nowPlaying {
		t.Fatal("adjusting lyric size changed playback or left the lyric pane")
	}
}

// Resizing paused lyrics used to follow stale line geometry; the same later line stays at its reading position and remains seekable after resizing.
func TestNowPlayingLyricSizeKeepsCurrentLine(t *testing.T) {
	a := lyricSizeTestApp()
	var lines []lyrics.Line
	for i := range 12 {
		lines = append(lines, lyrics.Line{At: time.Duration(i*10) * time.Second, Text: fmt.Sprintf("第%02d句歌词", i+1), Translation: "A translated lyric"})
	}
	a.pl.SetLyrics(lines)
	tt := lyricSizeTester(a, 1200, 800)
	// Seek after the pane has laid out so the initial anchor uses its final viewport.
	a.pl.Seek(65 * time.Second)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	before, ok := tt.Find("第07句歌词")
	if !ok {
		t.Fatal("cannot target the current later lyric")
	}
	if err := tt.Click("歌词字号"); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		if err := tt.Click("歌词字号增大"); err != nil {
			t.Fatal(err)
		}
	}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if lyricsFontSize(&a.settings) != 60 {
		t.Fatalf("the buttons did not reach the largest lyric size: %v", lyricsFontSize(&a.settings))
	}
	after, ok := tt.Find("第07句歌词")
	beforeMid, afterMid := before.Y+before.H/2, after.Y+after.H/2
	if !ok || math.Abs(float64(afterMid-beforeMid)) > 3 {
		t.Fatalf("resizing lost the current reading position: before=%v after=%v found=%v", before, after, ok)
	}
	if err := tt.Click("第07句歌词"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.pl.Position() != time.Minute || a.pl.Playing() || a.lyricAt != 6 {
		t.Fatalf("the enlarged line no longer seeks correctly: position=%v playing=%v line=%d", a.pl.Position(), a.pl.Playing(), a.lyricAt)
	}
}

// NM_FRAMES saves the lyric size buttons and long translated lyrics at both size limits in regular and narrow windows.
func TestNowPlayingLyricSizeFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip("NM_FRAMES not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, scene := range []struct {
		w, h int
		size float64
		dark bool
	}{
		{1200, 800, 18, false},
		{1200, 800, 60, true},
		{860, 560, 18, false},
		{860, 560, 60, true},
	} {
		name := fmt.Sprintf("%dx%d-%g", scene.w, scene.h, scene.size)
		t.Run(name, func(t *testing.T) {
			a := lyricSizeTestApp()
			a.settings.LyricsFontSize = scene.size
			a.comments.total = 12345678
			a.pl.Seek(42 * time.Second)
			tt := lyricSizeTester(a, scene.w, scene.h)
			tt.SetDark(scene.dark)
			tt.Frame()
			f, err := os.Create(filepath.Join(dir, "lyric-size-"+name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := png.Encode(f, tt.Image()); err != nil {
				t.Fatal(err)
			}
		})
	}
}
