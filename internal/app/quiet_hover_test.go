package app

import (
	"fmt"
	"image"
	"testing"
	"time"

	"lilt/internal/media/qqmusic"

	"github.com/egoist/mygo/ui"
)

// The song list glides between rows and suppresses the capsule and heart while the wheel moves.
func TestQuietHoverTrackList(t *testing.T) {
	a := newTestApp()
	tracks := make([]qqmusic.Track, 32)
	for i := range tracks {
		tracks[i] = qqmusic.Track{ID: int64(i + 1), Name: fmt.Sprintf("Track %d", i)}
	}
	state := &listScrollState{}
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		a.pal = paletteFor(c.Theme())
		a.trackRowsWithState(c, state, tracks, false, func(*ui.Context) {})
	}, 800, 420)
	r, ok := tt.Find(tracks[2].Name)
	if !ok {
		t.Fatal("test track is missing")
	}
	x, y := r.X+20, r.Y+r.H/2
	heart := func() bool { _, ok := tt.Find("喜欢"); return ok }
	other, ok := tt.Find(tracks[1].Name)
	if !ok {
		t.Fatal("adjacent test track is missing")
	}
	rest := tt.Image()
	if _, ok := tt.Find("3"); !ok {
		t.Fatal("test track did not show its rank at rest")
	}
	tt.Move(other.X+20, other.Y+other.H/2)
	tt.Advance(80 * time.Millisecond)
	tt.Move(x, y)
	afterMove := builds
	assertHoverGlideStarted(t, tt, rest, other, r)
	if builds != afterMove {
		t.Fatal("track capsule animation rebuilt the view before dwell")
	}
	tt.Advance(400 * time.Millisecond)
	if !heart() {
		t.Fatal("hover did not reveal the heart")
	}
	if _, ok := tt.Find("3"); ok {
		t.Fatal("hover did not replace the track rank with its play affordance")
	}
	tt.Wheel(x, y, 0, 180)
	tt.Advance(rowHoverFadeDuration + 20*time.Millisecond)
	if state.Scroll.Y == 0 {
		t.Fatal("wheel did not scroll the list")
	}
	if heart() {
		t.Fatal("heart stayed visible while the wheel was moving")
	}
	tt.Advance(time.Second)
	if !heart() {
		t.Fatal("hover did not return under the stationary pointer")
	}

	tt.Scroll(x, y, 0, 58)
	tt.Advance(rowHoverFadeDuration + 10*time.Millisecond)
	tt.Move(x+1, y)
	if heart() {
		t.Fatal("one DIP of pointer motion ended suppression early")
	}
	tt.Move(x+5, y)
	tt.Advance(rowHoverRevealDelay + 10*time.Millisecond)
	if !heart() {
		t.Fatal("intentional pointer motion did not restore hover")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Scroll(x, y, 0, 58)
	tt.Advance(130 * time.Millisecond)
	assertHoverHidden(t, tt, rest, r)
	tt.Advance(time.Second)
	tt.Move(2, 2)
	tt.Advance(300 * time.Millisecond)
	assertHoverHidden(t, tt, rest, r)
	if tt.FramePending() {
		t.Fatal("settled track capsule kept requesting frames")
	}
}

// A fast pointer sweep moves the capsule without showing any row actions.
func TestQuietHoverFastSweep(t *testing.T) {
	_, tt := quietHoverTrackTester()
	rest := tt.Image()
	var previous ui.Rect
	for i := range 5 {
		r, ok := tt.Find(fmt.Sprintf("Dwell track %d", i+1))
		if !ok {
			t.Fatal("test track is missing")
		}
		tt.Move(r.X+20, r.Y+r.H/2)
		if i == 1 {
			assertHoverGlideStarted(t, tt, rest, previous, r)
		} else {
			tt.Advance(40 * time.Millisecond)
		}
		// Check all previously passed rows as well as the current row.
		for j := range 5 {
			if _, ok := tt.Find(fmt.Sprint(j + 1)); !ok {
				t.Fatalf("track %d lost its number during the sweep", j+1)
			}
		}
		if _, ok := tt.Find("喜欢"); ok {
			t.Fatal("an unliked heart appeared during the sweep")
		}
		previous = r
	}
	tt.Move(2, 2)
	tt.Advance(rowHoverRevealDelay + rowHoverFadeDuration)
	if _, ok := tt.Find("喜欢"); ok || tt.FramePending() {
		t.Fatal("a passed row woke up after the pointer left")
	}
}

// A dwell continues across a row, crossfades its actions, then settles after leaving.
func TestQuietHoverDwell(t *testing.T) {
	_, tt := quietHoverTrackTester()
	r, ok := tt.Find("Dwell track 2")
	if !ok {
		t.Fatal("test track is missing")
	}
	rest := tt.Image()
	y := r.Y + r.H/2
	tt.Move(r.X+20, y)
	tt.Advance(80 * time.Millisecond)
	tt.Move(r.X+40, y)
	tt.Advance(30 * time.Millisecond)
	if _, ok := tt.Find("喜欢"); ok {
		t.Fatal("heart appeared before dwell elapsed")
	}
	tt.Advance(50 * time.Millisecond)
	if _, ok := tt.Find("喜欢"); !ok {
		t.Fatal("horizontal movement restarted the dwell")
	}
	if _, ok := tt.Find("2"); !ok || !tt.FramePending() {
		t.Fatal("the number disappeared before the crossfade finished")
	}
	tt.Advance(rowHoverFadeDuration)
	if _, ok := tt.Find("2"); ok {
		t.Fatal("the number was still visible after the fade")
	}
	im := tt.Image()
	slot := image.Rect(int(r.X+12), int(y-8), int(r.X+38), int(y+8))
	bg := im.RGBAAt(slot.Min.X, slot.Min.Y)
	if quietHoverInk(im, slot) == slot.Dx()*slot.Dy()*(int(bg.R)+int(bg.G)+int(bg.B)) {
		t.Fatal("the play icon did not paint in the track number slot")
	}
	tt.Move(2, 2)
	tt.Advance(40 * time.Millisecond)
	if !tt.FramePending() {
		t.Fatal("leaving the row did not animate the fade-out")
	}
	tt.Advance(rowHoverFadeDuration)
	if _, ok := tt.Find("喜欢"); ok {
		t.Fatal("the unliked heart stayed visible after the fade")
	}
	if _, ok := tt.Find("2"); !ok || tt.FramePending() {
		t.Fatal("the number and animation did not settle after leaving the row")
	}
	assertHoverHidden(t, tt, rest, r)
}

// A row click starts playback even when the pointer has just entered it.
func TestQuietHoverClickBeforeDwell(t *testing.T) {
	a, tt := quietHoverTrackTester()
	r, ok := tt.Find("Dwell track 2")
	if !ok {
		t.Fatal("test track is missing")
	}
	x, y := r.X+20, r.Y+r.H/2
	tt.Move(x, y)
	tt.ClickAt(x, y)
	if tr := a.pl.Current(); tr == nil || tr.ID != 2 || !a.pl.Playing() {
		t.Fatalf("click before dwell did not start the requested track: %v", tr)
	}
}

func quietHoverTrackTester() (*app, *ui.Tester) {
	a := newTestApp()
	tracks := make([]qqmusic.Track, 5)
	for i := range tracks {
		tracks[i] = qqmusic.Track{ID: int64(i + 1), Name: fmt.Sprintf("Dwell track %d", i+1)}
	}
	state := &listScrollState{}
	tt := ui.NewTester(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		a.trackRowsWithState(c, state, tracks, false, func(*ui.Context) {})
	}, 800, 420)
	return a, tt
}

func hoverSample(r ui.Rect) (int, int) { return int(r.X + 5), int(r.Y + r.H/2) }

func assertHoverHidden(t *testing.T, tt *ui.Tester, rest *image.RGBA, r ui.Rect) {
	t.Helper()
	x, y := hoverSample(r)
	if got, want := tt.Image().RGBAAt(x, y), rest.RGBAAt(x, y); got != want {
		t.Fatalf("capsule remained visible at (%d, %d): %v, want %v", x, y, got, want)
	}
}

func assertHoverGlides(t *testing.T, tt *ui.Tester, rest *image.RGBA, from, to ui.Rect) {
	t.Helper()
	assertHoverGlideStarted(t, tt, rest, from, to)
	tt.Advance(400 * time.Millisecond)
	assertHoverHidden(t, tt, rest, from)
	x, y := hoverSample(to)
	if tt.Image().RGBAAt(x, y) == rest.RGBAAt(x, y) || tt.FramePending() {
		t.Fatal("capsule did not settle on the new row")
	}
}

func assertHoverGlideStarted(t *testing.T, tt *ui.Tester, rest *image.RGBA, from, to ui.Rect) {
	t.Helper()
	x, y := hoverSample(from)
	if tt.Image().RGBAAt(x, y) == rest.RGBAAt(x, y) {
		t.Fatalf("capsule did not start on the previous row at (%d, %d), moving from %v to %v", x, y, from, to)
	}
	tt.Advance(40 * time.Millisecond)
	gapY := int((min(from.Y+from.H, to.Y+to.H) + max(from.Y, to.Y)) / 2)
	gapX := int(from.X + from.W/2)
	if tt.Image().RGBAAt(gapX, gapY) == rest.RGBAAt(gapX, gapY) {
		t.Fatalf("capsule did not pass between rows at (%d, %d), moving from %v to %v", gapX, gapY, from, to)
	}
}

func quietHoverInk(im *image.RGBA, r image.Rectangle) int {
	sum := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			px := im.RGBAAt(x, y)
			sum += int(px.R) + int(px.G) + int(px.B)
		}
	}
	return sum
}
