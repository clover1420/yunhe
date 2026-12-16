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

// glideAxis tracks one coordinate of the hover capsule with a critically
// damped spring, keeping velocity across retargets so sweeping between rows
// never stalls or resets.
type glideAxis struct {
	pos, vel float64
}

func (a *glideAxis) set(v float32) {
	a.pos = float64(v)
	a.vel = 0
}

func (a *glideAxis) step(target float32, omega, dt float64) bool {
	t := float64(target)
	d0 := a.pos - t
	if math.Abs(d0) <= glidePosEpsilon && math.Abs(a.vel) <= glideVelEpsilon {
		a.pos, a.vel = t, 0
		return false
	}
	if dt > 0 {
		e := math.Exp(-omega * dt)
		c2 := a.vel + omega*d0
		d := (d0 + c2*dt) * e
		v := (a.vel - omega*c2*dt) * e
		if math.Abs(d) <= glidePosEpsilon && math.Abs(v) <= glideVelEpsilon {
			a.pos, a.vel = t, 0
			return false
		}
		a.pos, a.vel = t+d, v
	}
	return true
}

const (
	hoverLeaveGrace = 32 * time.Millisecond
	glidePosEpsilon = 0.05
	glideVelEpsilon = 2.0
)

type glideState struct {
	shown       bool
	animating   bool
	wasActive   bool
	x, y, w, h  glideAxis
	to          ui.Rect
	rowRect     ui.Rect
	alpha, goal float32
	leaveGrace  float64
	lastPaint   time.Time
}

func (st *glideState) setRect(r ui.Rect) {
	st.x.set(r.X)
	st.y.set(r.Y)
	st.w.set(r.W)
	st.h.set(r.H)
	st.to, st.rowRect = r, r
}

func (st *glideState) pos() ui.Rect {
	return ui.Rect{X: float32(st.x.pos), Y: float32(st.y.pos), W: float32(st.w.pos), H: float32(st.h.pos)}
}

// Glide gives this build its own capsule target. Virtual list rows write it
// during layout, so Draw reads it at paint time along with ordinary rows'
// targets. Only the animation state survives the next build.
func Glide(c *ui.Context, container ui.Element, fill ui.Color, radius float32, duration time.Duration, top, bottom float32) *Target {
	st := ui.Local(container, "hover-glide", func() glideState { return glideState{} })
	target := &Target{}
	bounds := container.LayoutBounds()
	reduceMotion := c.Preferences().ReduceMotion
	omega := 6.64 / duration.Seconds()
	container.Draw(func(p *ui.Painter, r ui.Rect) {
		now := p.Now()
		dt := 0.0
		if st.animating && !st.lastPaint.IsZero() {
			dt = min(0.05, max(0, now.Sub(st.lastPaint).Seconds()))
		}
		st.lastPaint = now

		rect := target.rect
		rect.X -= bounds.X
		rect.Y -= bounds.Y
		hasRow := (target.active || target.anchor) && rect.W > 0 && rect.H > 0
		active := target.active && hasRow
		anchor := target.anchor && hasRow

		if hasRow {
			jumpLimit := 7.0 * float64(rect.H)
			switch {
			case !st.shown || reduceMotion || math.Abs(float64(rect.Y)-st.y.pos) > jumpLimit:
				st.setRect(rect)
			case rect == st.rowRect:
				// Same row: nothing to retarget.
			default:
				st.to, st.rowRect = rect, rect
			}
			st.shown = true
		}

		if active {
			st.leaveGrace = 0
			st.wasActive = true
		} else if anchor || reduceMotion {
			st.leaveGrace = 0
			st.wasActive = false
		} else if st.wasActive {
			st.wasActive = false
			if st.alpha > 0 {
				st.leaveGrace = hoverLeaveGrace.Seconds()
			}
		}

		fadeDt := dt
		if !active && st.leaveGrace > 0 {
			if dt >= st.leaveGrace {
				fadeDt = dt - st.leaveGrace
				st.leaveGrace = 0
			} else {
				st.leaveGrace -= dt
				fadeDt = 0
			}
		}
		wantAlpha := float32(0)
		if active || st.leaveGrace > 0 {
			wantAlpha = 1
		}
		if wantAlpha != st.goal {
			st.goal = wantAlpha
			if !st.animating && active && st.alpha == 0 {
				fadeDt = 1.0 / 120
			}
		}
		if reduceMotion || (anchor && st.alpha == 0) {
			st.alpha = wantAlpha
		} else if fadeDt > 0 {
			st.alpha = wantAlpha + (st.alpha-wantAlpha)*float32(math.Exp(-52*fadeDt))
		}
		if math.Abs(float64(st.alpha-wantAlpha)) <= 0.005 {
			st.alpha = wantAlpha
		}
		if st.alpha == 0 && !active && st.leaveGrace == 0 {
			st.shown = anchor && hasRow
			if st.shown {
				st.setRect(st.to)
			} else {
				st.rowRect = ui.Rect{}
			}
			st.animating = false
			return
		}

		moving := false
		if st.shown {
			moving = st.x.step(st.to.X, omega, dt) ||
				st.y.step(st.to.Y, omega, dt) ||
				st.w.step(st.to.W, omega, dt) ||
				st.h.step(st.to.H, omega, dt)
		}
		needFrame := st.alpha != wantAlpha || st.leaveGrace > 0 || moving
		st.animating = needFrame
		if needFrame {
			p.AnimationFrame()
		}

		pill := st.pos()
		clip := ui.Rect{X: r.X, Y: r.Y + top, W: r.W, H: r.H - top - bottom}
		if target.hasClip {
			cx := target.clip
			x, y := max(clip.X, r.X+cx.X-bounds.X), max(clip.Y, r.Y+cx.Y-bounds.Y)
			right := min(clip.X+clip.W, r.X+cx.X-bounds.X+cx.W)
			bottomEdge := min(clip.Y+clip.H, r.Y+cx.Y-bounds.Y+cx.H)
			clip = ui.Rect{X: x, Y: y, W: right - x, H: bottomEdge - y}
		}
		if st.alpha > 0 && clip.W > 0 && clip.H > 0 {
			color := fill.Alpha(st.alpha)
			p.Clip(clip, 0, func() {
				dx, dy := pill.X-st.to.X, pill.Y-st.to.Y
				if dx != 0 || dy != 0 {
					base := ui.Rect{X: r.X + st.to.X, Y: r.Y + st.to.Y, W: pill.W, H: pill.H}
					p.Transform(ui.Translation(dx, dy), 0, 0, func() {
						p.Fill(base, color, radius)
					})
					return
				}
				p.Fill(ui.Rect{X: r.X + pill.X, Y: r.Y + pill.Y, W: pill.W, H: pill.H}, color, radius)
			})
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
