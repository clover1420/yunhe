package nowplaying

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Now Playing grows calm while it is left alone: the pointer still for
// calmStill, or out of the window for calmAway. The controls fade away, but
// those that take room in the cover's column fold up, so the cover grows
// into it; the pointer moving, or a press, brings them back. Nothing calms
// while something is held or open.

const (
	calmStill = 3 * time.Second
	calmAway  = 1200 * time.Millisecond
)

// CalmState follows the pointer over Now Playing.
type CalmState struct {
	At    mygo.Point // the pointer on the screen
	Size  ui.Point   // of the window, as last built
	Woke  bool       // pressed, scrolled or typed on while calm
	In    bool       // whether the pointer was in the view
	Calm  bool       // calm, or growing so
	Moved time.Time  // the pointer last moved, came in or went out
	// Folded is how tall each piece that folds up was, open.
	Folded map[string]float32
	// InfoH is how tall what plays (title and artist) came out, and Under
	// how tall what goes under it, last laid out awake.
	InfoH, Under float32
	// CardA and CardC are whether the cover went beside the title last,
	// awake and calm.
	CardA, CardC bool
}

// FoldedTotal is how much room the pieces that fold up take, open.
func (st *CalmState) FoldedTotal() float32 {
	var sum float32
	for _, h := range st.Folded {
		sum += h
	}
	return sum
}

// Calmness is how calm Now Playing is, 0 to 1, animated, for root, the
// view: it hides the pointer while calm over it.
func Calmness(c *ui.Context, d Deps, root ui.Element, pointerIn bool) float32 {
	st := d.Calm
	if st == nil || d.Settings == nil {
		return 0
	}
	now := c.Now()
	// Where the pointer is on the screen, asked as the view is built:
	// awake, it is built again only once the pointer may have been still
	// long enough, not each time it moves, which would build all of Now
	// Playing at the pointer's rate. Calm, it is built as the pointer
	// moves over it, for the first move to wake it.
	if st.Calm {
		root.PointerPosition()
	}
	p := npCursor()
	w, h := c.Size()
	size := ui.Point{X: w, Y: h}
	if pointerIn != st.In || pointerIn && p != st.At || size != st.Size || st.Woke || st.Moved.IsZero() {
		st.Moved = now
	}
	st.Size, st.Woke = size, false
	st.At, st.In = p, pointerIn
	wait := calmAway
	if st.In {
		wait = calmStill
	}
	busy := d.Busy != nil && d.Busy()
	calm := d.Settings.NpCalm && !busy && d.Player.Current() != nil && *d.Pane != PaneWall
	if calm {
		if left := wait - now.Sub(st.Moved); left > 0 {
			calm = false
			c.After(left)
		}
	}
	st.Calm = calm
	target := float32(0)
	if calm {
		target = 1
	}
	// Calming is slow and even, nothing in a hurry; waking is quicker, for
	// the controls to be there as soon as they are wanted, but not abrupt.
	anim := ui.Animation{Duration: 1100 * time.Millisecond, Ease: calmEase}
	if !calm {
		anim = ui.Animation{Duration: 800 * time.Millisecond, Ease: wakeEase}
	}
	if c.Preferences().ReduceMotion {
		anim = ui.Animation{}
	}
	return root.AnimateTo("calm", target, anim)
}

// calmEase starts and ends gently; wakeEase starts sooner, for the controls
// to answer the pointer, but not with the jump of a fast ease.
var (
	calmEase = ui.CubicBezier(0.45, 0, 0.2, 1)
	wakeEase = ui.CubicBezier(0.3, 0, 0.15, 1)
)

// CalmFade is how far the controls have faded at calmness k: they are gone
// by its middle, before anything moves much. The calmness is eased already:
// these take their part of it as it is.
func CalmFade(k float32) float32 { return clamp01(k / 0.5) }

// CalmLay is how far the layout has gone to its calm one at calmness k: it
// starts once the controls are mostly faded, so nothing moves while it can
// still be read.
func CalmLay(k float32) float32 { return clamp01((k - 0.2) / 0.8) }

// CalmCover lies over a calm Now Playing, under its top strip (which drags
// the window), with no pointer: the pointer over a button or a line of
// lyrics took theirs, a hand, and stayed. The first press, wheel or key on
// it wakes the view, and does nothing else.
func CalmCover(c *ui.Context, d Deps) {
	st := d.Calm
	if st == nil || !st.Calm || !st.In {
		return
	}
	top := float32(0)
	if d.TopBar != nil {
		top = d.TopBar(c)
	}
	cover := ui.Box(c.Key("np-calm-cover")).Absolute().Top(top).Left(0).Right(0).Bottom(0).Cursor(ui.CursorNone)
	cover.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerMove {
			return false
		}
		st.Woke = true
		c.AnimationFrame()
		return true
	})
}

// Fade fades e as Now Playing calms, and lets the pointer through it once
// mostly gone: a first touch then wakes the view rather than pressing what
// was there.
func Fade(e ui.Element, calm float32) ui.Element {
	if calm <= 0 {
		return e
	}
	e.Opacity(1 - calm)
	if calm > 0.5 {
		e.PassThrough()
	}
	return e
}

// Fold is a piece of the cover's column that folds up as Now Playing calms,
// fading as it goes: as tall as body is, open, and none at all once calm.
func Fold(c *ui.Context, d Deps, key string, calm float32, body func()) ui.Element {
	st := d.Calm
	if st == nil {
		return ui.Column(c.Key(key)).Children(body)
	}
	outer := Fade(ui.Box(c.Key(key)), CalmFade(calm))
	if calm > 0 {
		// Clipped only as it folds: awake, what stands out of it shows
		// whole, as the volume's percent over its slider.
		outer.ClipY()
	}
	if h := st.Folded[key]; calm > 0 && h > 0 {
		outer.MaxHeight(h * (1 - CalmLay(calm)))
	}
	outer.Children(func() {
		inner := ui.Column(c.Key("open")).Children(body)
		if b := inner.LayoutBounds(); b.H > 0 {
			if st.Folded == nil {
				st.Folded = map[string]float32{}
			}
			if _, ok := st.Folded[key]; !ok {
				// Not measured while awake, as when the pane it shows has
				// just appeared: take it now, and fold on the next frame.
				st.Folded[key] = b.H
				if calm > 0 {
					c.AnimationFrame()
				}
			} else if calm == 0 {
				st.Folded[key] = b.H
			}
		}
	})
	if calm >= 1 {
		// Folded away: nothing of it to paint or click, whatever the room
		// it was measured to take.
		outer.Invisible()
	}
	return outer
}

// npCursor is where the pointer is on the screen; tests, with no app running
// to ask, get the origin, and may replace it.
var npCursor = func() mygo.Point {
	if !mygo.App.IsReady() {
		return mygo.Point{}
	}
	return mygo.Screen.CursorScreenPoint()
}
