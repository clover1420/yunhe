// Package hoverfx holds the quiet hover behaviour the pages and the app
// share: a capsule that glides between rows, rows that stay unlit while the
// wheel moves under a stationary pointer, and the actions of a row that fade
// in once the pointer dwells on it.
package hoverfx

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/ui/base/theme"
)

// ScrollQuiet is how long a stationary pointer stays unlit after the wheel
// moved the rows under it.
const ScrollQuiet = 160 * time.Millisecond

// ListGlideDuration is how long the hover capsule takes to slide between
// rows.
const ListGlideDuration = 175 * time.Millisecond

// RowRevealDelay is how long the pointer must rest on a row before its
// actions show.
const RowRevealDelay = 120 * time.Millisecond

// RowFadeDuration is how long a row's actions take to fade in or out.
const RowFadeDuration = 120 * time.Millisecond

// RowReveal reports whether a row's actions show: once the pointer has dwelt
// on it, or whenever the keyboard focus is on it.
func RowReveal(c *ui.Context, row ui.Element, hovered bool) bool {
	st := ui.Local(row, "hover-dwell", func() struct{ entered time.Time } {
		return struct{ entered time.Time }{}
	})
	if !hovered {
		st.entered = time.Time{}
	}
	if row.FocusVisible() {
		return true
	}
	if !hovered {
		return false
	}
	now := c.Now()
	if st.entered.IsZero() {
		st.entered = now
	}
	if wait := RowRevealDelay - now.Sub(st.entered); wait > 0 {
		c.After(wait)
		return false
	}
	return true
}

type scrollState struct {
	lastY        float32
	hasY         bool
	quietUntil   time.Time
	frozen       bool
	freezeX      float32
	freezeY      float32
	hasFreezePos bool
}

// ScrollAllowed keeps a stationary pointer from lighting up passing rows.
// Call it after TrackScroll and before building the rows.
func ScrollAllowed(c *ui.Context, container ui.Element, scrollY float32) bool {
	st := ui.Local(container, "scroll-quiet", func() scrollState { return scrollState{} })
	dy := scrollY - st.lastY
	moving := st.hasY && (dy > 0.5 || dy < -0.5)
	st.lastY, st.hasY = scrollY, true
	if !moving && !st.frozen {
		return true
	}

	now := c.Now()
	if !moving && !now.Before(st.quietUntil) {
		st.frozen = false
		return true
	}
	x, y, over := container.PointerPosition()
	if moving {
		st.frozen = true
		st.freezeX, st.freezeY, st.hasFreezePos = x, y, over
		st.quietUntil = now.Add(ScrollQuiet)
	} else if over {
		dx, dy := x-st.freezeX, y-st.freezeY
		if !st.hasFreezePos || dx*dx+dy*dy > 2.5*2.5 {
			st.frozen = false
			return true
		}
	}
	if over {
		c.After(st.quietUntil.Sub(now))
	}
	return false
}

// QuietRowBackground is the background of a row at rest, hovered or engaged.
// A playing row keeps the app's accent text and a quiet neutral surface.
func QuietRowBackground(row ui.Element, p theme.Palette, playing, hovered bool) ui.Color {
	engaged := row.Pressed() || row.FocusVisible()
	bg := ui.Transparent
	switch {
	case playing && (hovered || engaged):
		bg = p.Press
	case playing:
		bg = p.Hover
	case engaged:
		bg = p.Press
	case hovered:
		bg = HoverTint(p)
	}
	return row.AnimateColor("bg", bg, ui.Animation{Duration: 100 * time.Millisecond})
}

// HoverTint is the paler tint a row takes under the pointer, so the capsule
// gliding behind it reads through.
func HoverTint(p theme.Palette) ui.Color {
	if p.Hover.A > 0 && p.Hover.A < 255 {
		return p.Hover.Alpha(0.65)
	}
	return p.Hover.Alpha(0.52)
}

// Target records where the hover capsule goes this build: a row highlighted
// as engaged, or a plain hovered row.
type Target struct {
	active, anchor bool
	rect, clip     ui.Rect
	hasClip        bool
}

// Active reports whether the capsule shows for a hovered row.
func (t *Target) Active() bool { return t != nil && t.active }

// Anchor reports whether the capsule sits on an engaged row.
func (t *Target) Anchor() bool { return t != nil && t.anchor }

// Clip is the rectangle the capsule stays inside, where a scroll viewport
// set it.
func (t *Target) Clip() (ui.Rect, bool) {
	if t == nil {
		return ui.Rect{}, false
	}
	return t.clip, t.hasClip
}

// SetClip keeps the capsule inside r, which a scroll viewport sets so it does
// not paint past the rows it holds.
func (t *Target) SetClip(r ui.Rect) {
	if t == nil {
		return
	}
	t.clip, t.hasClip = r, true
}

// Row records row as where the capsule goes, if it is hovered or focused.
func (t *Target) Row(row ui.Element, highlighted, hovered bool) {
	if t == nil {
		return
	}
	if !hovered && (t.active || t.anchor || !row.FocusVisible()) {
		return
	}
	if r := row.LayoutBounds(); r.W > 0 && r.H > 0 {
		*t = Target{active: !highlighted, anchor: highlighted, rect: r}
	}
}

// Background keeps each row's own selection and engaged feedback. A nil
// target lets a row keep its individual hover instead.
func (t *Target) Background(row ui.Element, p theme.Palette, playing, hovered bool) {
	if t != nil {
		t.Row(row, playing, hovered)
		hovered = false
	}
	row.Background(QuietRowBackground(row, p, playing, hovered))
}

type glideState struct {
	shown         bool
	from, pos, to ui.Rect
	elapsed       float64
	alpha, goal   float32
	clip          ui.Rect
	hasClip       bool
	lastPaint     time.Time
}

// Glide gives this build its own capsule target. Virtual list rows write it
// during layout, so Draw reads it at paint time along with ordinary rows'
// targets. Only the animation state survives the next build.
func Glide(c *ui.Context, container ui.Element, fill ui.Color, radius float32, duration time.Duration, top, bottom float32) *Target {
	st := ui.Local(container, "hover-glide", func() glideState { return glideState{} })
	target := &Target{}
	bounds := container.LayoutBounds()
	reduceMotion := c.Preferences().ReduceMotion
	container.Draw(func(p *ui.Painter, r ui.Rect) {
		now := p.Now()
		dt := min(0.25, max(0, now.Sub(st.lastPaint).Seconds()))
		if st.lastPaint.IsZero() {
			dt = 0
		}
		st.lastPaint = now

		moveDt := dt
		if target.active || target.anchor {
			rect := target.rect
			rect.X -= bounds.X
			rect.Y -= bounds.Y
			if !st.shown || target.anchor || reduceMotion || math.Abs(float64(rect.Y-st.pos.Y)) > 4.5*float64(rect.H) {
				st.pos, st.from, st.to = rect, rect, rect
			} else if rect != st.to {
				st.from, st.to, st.elapsed = st.pos, rect, 0
				moveDt = 0
			}
			st.shown = true
			st.clip, st.hasClip = target.clip, target.hasClip
			st.clip.X -= bounds.X
			st.clip.Y -= bounds.Y
		}

		wantAlpha := float32(0)
		if target.active {
			wantAlpha = 1
		}
		fadeDt := dt
		if wantAlpha != st.goal {
			st.goal = wantAlpha
			fadeDt = min(dt, 1.0/120)
		}
		if target.anchor || reduceMotion {
			st.alpha = wantAlpha
		} else {
			st.alpha = wantAlpha + (st.alpha-wantAlpha)*float32(math.Exp(-45*fadeDt))
		}
		if math.Abs(float64(st.alpha-wantAlpha)) <= 0.005 {
			st.alpha = wantAlpha
		}
		if st.alpha == 0 && !target.active {
			st.shown = target.anchor
			return
		}

		// The critically damped step response reaches 99% at the configured
		// duration. Start each change at the painted position.
		if st.pos != st.to {
			st.elapsed += moveDt
			t := 6.64 * st.elapsed / duration.Seconds()
			remaining := float32((1 + t) * math.Exp(-t))
			st.pos = ui.Rect{
				X: GlideCoordinate(st.from.X, st.to.X, remaining),
				Y: GlideCoordinate(st.from.Y, st.to.Y, remaining),
				W: GlideCoordinate(st.from.W, st.to.W, remaining),
				H: GlideCoordinate(st.from.H, st.to.H, remaining),
			}
		}
		if st.alpha != wantAlpha || st.pos != st.to {
			p.AnimationFrame()
		}
		pill := st.pos
		pill.X += r.X
		pill.Y += r.Y
		clip := ui.Rect{X: r.X, Y: r.Y + top, W: r.W, H: r.H - top - bottom}
		if st.hasClip {
			x, y := max(clip.X, r.X+st.clip.X), max(clip.Y, r.Y+st.clip.Y)
			right := min(clip.X+clip.W, r.X+st.clip.X+st.clip.W)
			bottom := min(clip.Y+clip.H, r.Y+st.clip.Y+st.clip.H)
			clip = ui.Rect{X: x, Y: y, W: right - x, H: bottom - y}
		}
		if st.alpha > 0 && clip.W > 0 && clip.H > 0 {
			p.Clip(clip, 0, func() { p.Fill(pill, fill.Alpha(st.alpha), radius) })
		}
	})
	return target
}

// GlideCoordinate eases a coordinate towards to, snapping when it is within
// a quarter pixel.
func GlideCoordinate(from, to, remaining float32) float32 {
	delta := (from - to) * remaining
	if delta >= -0.25 && delta <= 0.25 {
		return to
	}
	return to + delta
}

// SidebarForeground is the text colour of a sidebar row: its resting colour,
// brightening as the pointer rests on it or it takes the keyboard focus.
func SidebarForeground(b ui.Element, p theme.Palette, resting ui.Color, allowHover bool) ui.Color {
	if b.FocusVisible() || (allowHover && b.Hovered()) {
		resting = p.Text
	}
	return b.AnimateColor("fg", resting, ui.Animation{Duration: 120 * time.Millisecond})
}

// BoolFloat is 1 for true and 0 for false, for AnimateTo targets.
func BoolFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
