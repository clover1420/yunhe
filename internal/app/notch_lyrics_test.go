package app

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/media/lyrics"
	"lilt/internal/media/qqmusic"
)

func notchWhitePixels(img *image.RGBA, area image.Rectangle) int {
	count := 0
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			p := img.RGBAAt(x, y)
			if min(p.R, p.G, p.B) > 200 {
				count++
			}
		}
	}
	return count
}

func TestNotchWordRefreshOnlyWhenSinging(t *testing.T) {
	for _, test := range []struct {
		name     string
		position time.Duration
		playing  bool
		plain    bool
		animate  bool
	}{
		{"singing", 2 * time.Second, true, false, true},
		{"paused", 2 * time.Second, false, false, false},
		{"word gap", 5 * time.Second, true, false, false},
		{"finished", 9 * time.Second, true, false, false},
		{"plain LRC", 2 * time.Second, true, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			a := newTestApp()
			a.pl.Cue([]qqmusic.Track{{ID: 7, Name: "测试歌曲", Duration: 60000}})
			lines := lyrics.Build("", "", "[1000,7000]慢(1000,3000)唱(6000,2000)")
			if test.plain {
				lines = lyrics.Build("[00:01.00]慢唱", "", "")
			}
			a.pl.SetLyrics(lines)
			if test.playing {
				a.pl.Hold(test.position)
			} else {
				a.pl.Seek(test.position)
			}
			n, builds := &notch{Deps: a.notchDeps()}, 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.Root().Background(ui.Hex("#121212"))
				builds++
				n.Lyric(c, a.pl.Current(), ui.Center).Width(200)
			}, 200, 32)
			tt.Frame()
			before, pixels := builds, append([]byte(nil), tt.Image().Pix...)
			tt.Advance(500 * time.Millisecond)
			if test.animate {
				if frames := builds - before; frames < 10 || frames > 15 {
					t.Fatalf("active fill should refresh at 25 Hz, got %d builds in 500 ms", frames)
				}
			} else if builds != before || !bytes.Equal(pixels, tt.Image().Pix) {
				t.Fatal("paused, silent or line-timed lyrics kept repainting")
			}
			if test.plain && notchWhitePixels(tt.Image(), tt.Image().Bounds()) != 0 {
				t.Fatal("LRC estimated words must not be shown as precise timing")
			}
		})
	}
}

// Long sentences follow real playback in either direction, with all paint
// clipped to the lyric's box so it cannot cover album art or the level bars.
func TestNotchLongWordLine(t *testing.T) {
	line := lyrics.Build("", "", "[1000,9000]"+strings.Repeat("前奏 ", 20)+"(1000,1000)singing(2000,7000) 结束(9000,1000)")[0]
	a := newTestApp()
	a.pl.Cue([]qqmusic.Track{{ID: 7, Name: "长句", Duration: 60000}})
	a.pl.SetLyrics([]lyrics.Line{line})
	a.pl.Seek(5500 * time.Millisecond)
	n := &notch{Deps: a.notchDeps()}
	tt := ui.NewTester(func(c *ui.Context) {
		c.Root().Background(ui.Hex("#121212"))
		ui.Box(c).Size(150, 32).Children(func() {
			n.Lyric(c, a.pl.Current(), ui.Start).Absolute().Left(30).Top(8).Width(90)
		})
	}, 150, 32)
	tt.Frame()
	img := tt.Image()
	if notchWhitePixels(img, image.Rect(30, 0, 120, 32)) == 0 || notchWhitePixels(img, image.Rect(0, 0, 30, 32))+notchWhitePixels(img, image.Rect(120, 0, 150, 32)) != 0 {
		t.Fatal("long-line progress is either offscreen or escaped the lyric box")
	}
	before := append([]byte(nil), img.Pix...)
	a.pl.Seek(1100 * time.Millisecond)
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("paused backward seek did not scroll back")
	}
	a.pl.Seek(5500 * time.Millisecond)
	tt.Frame()
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("paused forward seek did not restore the sung word")
	}
}

func TestNotchWordViews(t *testing.T) {
	line := lyrics.Build("", "", "[1000,9000]一(1000,1000)二(2000,1000)三(3000,1000)四 (4000,1000)five (5000,1000)six (6000,1000)seven (7000,1500)eight(8500,1500)")[0]
	for _, expanded := range []bool{false, true} {
		t.Run(fmt.Sprintf("expanded=%v", expanded), func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Notch, a.settings.NotchVirtual, a.settings.NotchActivity = true, true, true
			a.pl.Cue([]qqmusic.Track{{ID: 7, Name: "逐字歌词", Duration: 60000}})
			a.pl.SetLyrics([]lyrics.Line{line})
			n := &notch{Deps: a.notchDeps(), Open: expanded, W0: 200, H0: 32, WinW: notchOpenW + 60, WinH: 240}
			a.notch = n
			tt := ui.NewTester(n.View, int(n.WinW), int(n.WinH))
			for _, pos := range []time.Duration{3500, 5600, 7600} {
				a.pl.Hold(pos * time.Millisecond)
				tt.Frame()
				tt.Advance(time.Second)
				r, ok := tt.Find(line.Text)
				if !ok || r.W <= 0 || r.H <= 0 || notchWhitePixels(tt.Image(), image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))) == 0 {
					t.Fatalf("lyric is inaccessible or has no visible word fill: %+v", r)
				}
				if dir := os.Getenv("NM_FRAMES"); dir != "" {
					f, err := os.Create(filepath.Join(dir, fmt.Sprintf("notch-words-expanded-%v-%d.png", expanded, pos)))
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(f, tt.Image())
					f.Close()
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			a.pl.Cue([]qqmusic.Track{{ID: 8, Name: "无歌词歌曲", Duration: 60000}})
			a.pl.SetLyrics(nil)
			tt.Frame()
			if !tt.HasText("暂无歌词") || tt.HasText(line.Text) {
				t.Fatal("changing songs left old word progress visible")
			}
		})
	}
}
