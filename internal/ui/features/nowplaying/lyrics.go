package nowplaying

import (
	"math"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"lilt/internal/core/settings"
	"lilt/internal/media/lyrics"
	"lilt/internal/media/player"
	"lilt/internal/media/qqmusic"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/base/hoverfx"
	"lilt/internal/ui/base/theme"
)

// lyricWordWake waits through genuine word gaps instead of keeping a 25 Hz loop.
func lyricWordWake(line lyrics.Line, position time.Duration) time.Duration {
	if !line.Timed {
		return 0
	}
	var next time.Duration
	for _, word := range line.Words {
		delay := time.Duration(0)
		if position < word.Start {
			delay = word.Start - position
		} else if position < word.End {
			delay = min(40*time.Millisecond, word.End-position)
		}
		if delay > 0 && (next == 0 || delay < next) {
			next = delay
		}
	}
	return next
}

// LyricsPane shows the lyrics of the song playing, the line sung lit, and
// brings it a third of the way down as it changes. Under a hot comment they
// nearly go, as Now Playing keeps it.
func LyricsPane(c *ui.Context, d Deps, tr *qqmusic.Track, h float32, anchor func() float32) {
	pl := d.Player
	lines, loaded := pl.Lyrics()
	ly := Lyrics{Player: pl, Settings: d.Settings, Scroll: d.LyricScroll, Glide: d.LyricGlide, At: d.LyricAt, Glow: d.GlowColor}
	if len(lines) == 0 {
		col := ui.Column(c).Grow(1)
		if loaded {
			col.Center()
		}
		dim, _ := d.QuietShown(c, col, tr, lines, loaded)
		QuietUnder(col, dim)
		col.Children(func() {
			if !loaded {
				d.Skeleton(c)
				return
			}
			ui.Text(c, "纯音乐，请欣赏").FontSize(24).FontWeight(700).TextColor(white.Alpha(0.4))
		})
		d.QuietCard(c, dim, max(80, h*0.24))
		return
	}
	pos := pl.Position()
	cur := lyrics.Index(lines, pos)
	// Redraw as the next line begins.
	if pl.Playing() && cur+1 < len(lines) {
		c.After(lines[cur+1].At - pos)
	}
	if *d.LyricTrack != tr.ID {
		*d.LyricTrack, *d.LyricAt = tr.ID, -2
		*d.LyricScroll, *d.LyricGlide, *d.LyricBrowse = ui.ScrollState{}, Glide{}, false
	}
	lag, resumed := lyricStep(c, d)
	// Redraw as the next line begins, and as the size popover changes it.
	size := float32(LyricsFontSize(d.Settings)) * npLyricGrow(d.PaneW)
	font := d.Settings.LyricsFont
	if font == "" {
		font = c.Theme().Font
	}
	if *d.LyricSize != size || *d.LyricFont != font {
		if *d.LyricSize != 0 {
			*d.LyricSizeAt = c.Now()
		}
		*d.LyricSize, *d.LyricFont, *d.LyricAt = size, font, -2
	}
	// Builds can repeat before layout commits. Keep waiting for that entire
	// frame, so following uses the new geometry rather than a previous pass.
	resized := !(*d.LyricSizeAt).IsZero() && (*d.LyricSizeAt).Equal(c.Now())

	scroll := ui.Scroll(c.Key("lyrics")).Grow(1).TrackScroll(d.LyricScroll).Padding(64, 8, h*0.55, 0)
	dim, quiet := d.QuietShown(c, scroll, tr, lines, loaded)
	if dim > 0.98 {
		// Under the hot comment, gone, not drawn faint.
		scroll.Invisible()
	}
	defer d.QuietCard(c, dim, max(80, h*0.24))
	ly.Font, ly.Browse = font, d.LyricBrowse
	TimedLines(c, ly, scroll, lines, pos, cur, lag, LinesStyle{Font: font, Size: size, TranslationSize: 17 * size / LyricsFontSizeDefault, Weight: 800, LineHeight: 1.25, Quiet: quiet, Center: d.Settings.CenterLyrics(), Blur: d.Settings.BlurLyrics(), Relayout: resized || resumed, Anchor: anchor}, nil)
}

// lyricStep steps the glide of the lyrics or captions, and leaves the line
// sung to the listener once they scroll.
func lyricStep(c *ui.Context, d Deps) (float32, bool) {
	if c.WindowHidden() {
		if !*d.LyricBrowse {
			*d.LyricResume = true
		}
		return 0, true
	}
	if *d.LyricResume {
		*d.LyricResume = false
		if !*d.LyricBrowse {
			// Restoration can replace the scroll offset without any user
			// input. Do not interpret that change as browsing. Follow using
			// the restored layout's committed bounds in the next frame.
			*d.LyricGlide = Glide{set: d.LyricScroll.Y}
			*d.LyricAt = -2
			*d.LyricResumeAt = c.Now()
		}
	}
	if !(*d.LyricResumeAt).IsZero() && (*d.LyricResumeAt).Equal(c.Now()) {
		return 0, true
	}
	lag, scrolled := d.LyricGlide.Step(c, d.LyricScroll)
	if scrolled {
		*d.LyricBrowse = true
	}
	return lag, false
}

// lyricsFollowButton floats at the foot of the lyrics while the listener
// reads them on their own, its arrow pointing up or down to the line sung:
// a click brings it back, and the lyrics follow it again.
func lyricsFollowButton(c *ui.Context, up bool) ui.Element {
	in := &ui.Motion{Y: 10, Scale: 0.96}
	label := "回到下方的当前歌词"
	if up {
		label = "回到上方的当前歌词"
	}
	var b ui.Element
	ui.Row(c).Absolute().Left(0).Right(8).Bottom(24).Justify(ui.Center).PassThrough().
		Transition(ui.ElementTransition{Animation: &ui.Snappy, Enter: in, Exit: in}).Children(func() {
		// A capsule of frosted light glass: it reads over any line under
		// it, which still shows through.
		b = ui.ButtonBase(c).Height(40).PaddingX(20).Gap(8).Radius(999).AlignItems(ui.Center).FocusRing(false).
			Label(label).Tooltip(label).TextColor(white).
			Material(glass.Blur{Radius: 20}).Border(1, white.Alpha(0.28)).Shadow(0, 8, 24, -6, theme.Shade(7))
		bg := white.Alpha(0.22)
		if b.Hovered() || b.FocusVisible() {
			bg = white.Alpha(0.3)
		}
		pose := ui.Pose{}
		if b.Pressed() {
			bg, pose.Scale = white.Alpha(0.36), 0.96
		}
		// The material takes the background's place: the light goes over it.
		fill := b.AnimateColor("bg", bg, ui.Animation{Duration: 140 * time.Millisecond})
		b.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(r, fill, r.H/2) }).AnimatePose(pose, ui.Snappy)
		b.Children(func() {
			// The arrow turns over as the line sung passes where the
			// listener reads.
			turn := float32(0)
			if up {
				turn = 180
			}
			ui.Box(c.Key("arrow")).Size(16, 16).AnimatePose(ui.Pose{Rotate: turn}, ui.Snappy).Children(func() {
				ui.Icon(c, appui.IconArrowDown).Size(16, 16)
			})
			ui.Text(c, "回到当前").FontSize(15).FontWeight(700).SingleLine()
		})
	})
	return b
}

// Lyrics is what the timed lines need of the app they draw in.
type Lyrics struct {
	Player   *player.Player
	Settings *settings.Settings
	Scroll   *ui.ScrollState
	Glide    *Glide
	At       *int
	Glow     *ui.Color
	Font     string
	Browse   *bool // the listener reads the lyrics on their own
}

// LinesStyle is how TimedLines sets its lines: the size, weight and
// leading of their type; quiet nearly hides them, under a hot comment.
type LinesStyle struct {
	Font            string
	Size            float32
	TranslationSize float32
	Weight          int
	LineHeight      float32
	Quiet           bool
	Relayout        bool // wait for the new size's committed bounds before following
	Center          bool // center the lines, rather than starting them at the left
	Blur            bool // blur the lines other than the one sung, the farther the more
	// Anchor is where the line sung comes to rest, from the top of the
	// scroll; zero keeps it a third of the way down.
	Anchor func() float32
}

// TimedLines fills scroll with lines that follow the track playing at
// pos: the line at cur lit, and brought to a third of the way down once
// it changes, but none with cur -1 before the first; a click on one seeks
// to it. The lines are held back by lag, how far the glide to the line
// lit has still to go (Glide). foot, if set, follows the lines.
// lyricLineOpacity sets the line sung at full brightness, the lines just
// sung or to come a little less, and the farther ones fainter.
func lyricLineOpacity(i, cur int) float32 {
	if cur < 0 {
		return 0.34
	}
	switch d := i - cur; {
	case d == 0:
		return 1
	case d == -1:
		return 0.22
	case d == -2:
		return 0.16
	case d < -2:
		return 0.12
	case d == 1:
		return 0.40
	case d == 2:
		return 0.30
	case d == 3:
		return 0.23
	default:
		return 0.18
	}
}

func TimedLines(c *ui.Context, l Lyrics, scroll ui.Element, lines []lyrics.Line, pos time.Duration, cur int, lag float32, st LinesStyle, foot func()) {
	pl := l.Player
	if st.Font == "" {
		st.Font = c.Theme().Font
	}
	var active ui.Element
	seeked := false
	align := ui.Start
	if st.Center {
		align = ui.Center
	}
	allowHover := true
	if l.Scroll != nil {
		allowHover = hoverfx.ScrollAllowed(c, scroll, l.Scroll.Y+lag)
	}
	scroll.Children(func() {
		col := ui.Column(c).Gap(4).Translate(0, -lag)
		if st.Center {
			// The lines, as wide as the view, center in it.
			col.AlignItems(ui.Center)
		}
		col.Children(func() {
			for i, line := range lines {
				pad, gap := max(float32(6), st.Size*0.25), max(float32(3), st.Size*0.14)
				b := ui.ButtonBase(c.Key(i)).Column().AlignItems(align).Padding(pad, 0).Gap(gap).FocusRing(false).Label(line.Text)
				on := i == cur
				alpha := lyricLineOpacity(i, cur)
				switch {
				case on:
					alpha = 1
				case b.Pressed():
					alpha = 0.88
				case b.FocusVisible() || (allowHover && b.Hovered()):
					alpha = 0.76
				}
				// Other lines blur the farther they are from the one sung,
				// as the perspective lyrics always did.
				blur := float32(0)
				if st.Blur && cur >= 0 && !on && !b.Hovered() && !b.FocusVisible() {
					distance := abs32(float32(i - cur))
					alpha *= 1 - 0.5*clamp01((distance-1)/4)
					k := 2 * lyricBlurLevel
					blur = min(4*k, 0.9*distance*k)
				}
				if st.Quiet {
					// Nearly gone under a hot comment.
					alpha *= QuietFaded
				}
				scale := float32(0.93)
				if on {
					scale = 1
				}
				origin := float32(0)
				if st.Center {
					origin = 0.5
				}
				b.TransformOrigin(origin, 0.5).AnimatePose(ui.Pose{Scale: scale}, ui.Animation{Spring: ui.SpringOptions{Duration: 520 * time.Millisecond, Bounce: 0.08}})
				b.Children(func() {
					// The line fades as a pose, in frames that only paint, rather
					// than building the view at the display's rate as it does.
					text := ui.Column(c).AlignItems(align).Gap(6)
					text.AnimatePose(ui.Pose{Fade: 1 - alpha}, ui.Animation{Duration: 380 * time.Millisecond})
					if st.Blur {
						text.Blur(text.AnimateTo("blur", blur, ui.Animation{Duration: 300 * time.Millisecond}))
					}
					text.Children(func() {
						if on && line.Timed && len(line.Words) > 0 {
							// The line sung fills word by word, each word's glyphs
							// sweeping from left to right as QQ Music draws it.
							timedWords(c, line, pos, st, align)
							if pl.Playing() {
								// Once a word ends, sleep until another starts instead of
								// rebuilding unchanged lyrics through a gap or the outro.
								if next := lyricWordWake(line, pos); next > 0 {
									c.After(next)
								}
							}
						} else {
							ui.Text(c, line.Text).Font(st.Font).FontSize(st.Size).FontWeight(st.Weight).LineHeight(st.LineHeight).LetterSpacing(-0.4).TextColor(white)
						}
						if line.Translation != "" {
							size := st.TranslationSize
							if size == 0 {
								size = 17
							}
							ui.Text(c, line.Translation).Font(st.Font).FontSize(size).FontWeight(600).TextColor(white.Alpha(0.7))
						}
						// The line sung again in light, over it and blurred.
						if on && l.glows() && !st.Quiet {
							l.lineGlow(c, line, pos, st)
						}
					})
				})
				if b.Clicked() {
					pl.Seek(line.At)
					seeked = true
				}
				if on {
					active = b
				}
			}
		})
		if foot != nil {
			foot()
		}
	})
	// followY is the offset that brings the line sung a third of the way
	// down, and whether the line is laid out for it yet.
	followY := func() (float32, bool) {
		if !active.Valid() {
			return 0, true
		}
		// Where the glide is going, without where it still is.
		box, lb := scroll.Bounds(), active.LayoutBounds()
		if lb.H <= 0 || box.H <= 0 {
			return 0, false
		}
		anchor := box.H * 0.36
		if st.Anchor != nil {
			if y := st.Anchor(); y > 0 {
				anchor = y
			}
		}
		rowCenter := lb.Y - box.Y + l.Scroll.Y + lb.H*0.5
		return min(max(0, rowCenter-anchor), l.Scroll.MaxY), true
	}
	if l.Browse != nil && *l.Browse && !st.Quiet {
		y, _ := followY()
		if lyricsFollowButton(c.Key("lyrics-follow"), y < l.Scroll.Y).Clicked() {
			*l.Browse, *l.At = false, -2
		}
	}
	if seeked {
		// A line chosen is sung from: the lyrics follow it again, once the
		// next frame finds it lit.
		if l.Browse != nil {
			*l.Browse, *l.At = false, -2
		}
		c.AnimationFrame()
		return
	}
	if st.Relayout {
		c.AnimationFrame()
		return
	}
	// Bring the line sung to a third of the way down, once it changed,
	// unless the listener scrolled away to read on their own.
	if cur != *l.At && (l.Browse == nil || !*l.Browse) {
		target, ok := followY()
		if !ok {
			return // not laid out yet: the next frame scrolls
		}
		*l.At = cur
		l.Glide.To(c, l.Scroll, target)
	}
}

// timedWords draws the line being sung: an invisible text keeps the wrapped
// line's box and height, and a layer over it paints the words under a karaoke
// sweep, the word being sung filling from left to right.
func timedWords(c *ui.Context, line lyrics.Line, pos time.Duration, st LinesStyle, align ui.Align) {
	style := func(e ui.Element) ui.Element {
		return e.Font(st.Font).FontSize(st.Size).FontWeight(st.Weight).LineHeight(st.LineHeight).LetterSpacing(-0.4)
	}
	// An invisible twin keeps the wrapped line's box and height for the layer
	// over it, without drawing a second copy of the text under the sweep.
	style(ui.Text(c.Key("words-space"), line.Text)).TextAlign(align).Invisible()
	texts := make([]string, len(line.Words))
	for i, wd := range line.Words {
		texts[i] = wd.Text
	}
	boundary := strings.Join(texts, "\x00")
	ui.Box(c.Key("words")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
		Draw(func(p *ui.Painter, r ui.Rect) { drawTimedWords(p, r, line, pos, st, align, boundary) })
}

// A word's sweep repaints every frame while it is sung, so its shaped layout
// and carets are kept across frames instead of reshaped at the display rate.
const timedWordsCacheLimit = 4

type timedWordsKey struct {
	text, boundary string
	font           ui.Font
	shape          ui.TextShape
}

type timedWordsGeom struct {
	layout                           *ui.TextLayout
	left, right, top, endTop, height []float32
}

type timedWordsCacheEntry struct {
	key  timedWordsKey
	geom *timedWordsGeom
}

var timedWordsCache struct {
	sync.Mutex
	entries [timedWordsCacheLimit]timedWordsCacheEntry
	count   int
}

func timedWordsGeometry(key timedWordsKey, words []lyrics.Word) *timedWordsGeom {
	cache := &timedWordsCache
	cache.Lock()
	defer cache.Unlock()
	for i := 0; i < cache.count; i++ {
		if cache.entries[i].key == key {
			entry := cache.entries[i]
			copy(cache.entries[1:i+1], cache.entries[:i])
			cache.entries[0] = entry
			return entry.geom
		}
	}
	spans := make([]ui.Span, len(words))
	for i, wd := range words {
		spans[i] = ui.Span{Text: wd.Text, LetterSpacing: -0.4}
	}
	geom := &timedWordsGeom{
		layout: ui.ShapeRichTextWith(spans, key.font, key.shape),
		left:   make([]float32, len(words)), right: make([]float32, len(words)),
		top: make([]float32, len(words)), endTop: make([]float32, len(words)),
		height: make([]float32, len(words)),
	}
	units := 0
	for i, span := range spans {
		start := geom.layout.Caret(units)
		for _, ch := range span.Text {
			units += utf16.RuneLen(ch)
		}
		end := geom.layout.Caret(units)
		geom.left[i], geom.right[i] = start.X, end.X
		geom.top[i], geom.endTop[i], geom.height[i] = start.Y, end.Y, start.H
	}
	copy(cache.entries[1:], cache.entries[:timedWordsCacheLimit-1])
	cache.entries[0] = timedWordsCacheEntry{key: key, geom: geom}
	cache.count = min(cache.count+1, timedWordsCacheLimit)
	return geom
}

func drawTimedWords(p *ui.Painter, r ui.Rect, line lyrics.Line, pos time.Duration, st LinesStyle, align ui.Align, boundary string) {
	font := ui.Font{Family: st.Font, Size: st.Size, Weight: st.Weight, LineHeight: st.LineHeight}
	geom := timedWordsGeometry(timedWordsKey{
		text: line.Text, boundary: boundary, font: font,
		shape: ui.TextShape{Width: r.W, Align: align},
	}, line.Words)
	rest, sung := white.Alpha(0.38), white
	colors := make([]ui.Color, len(line.Words))
	var fills []ui.Rect
	for i, wd := range line.Words {
		progress := wd.Progress(pos)
		if progress >= 1 {
			colors[i] = sung
		} else {
			colors[i] = rest
		}
		// A wrapped word has no single run to fill and turns over whole.
		left, right := geom.left[i], geom.right[i]
		if progress > 0 && progress < 1 && left != right && geom.top[i] == geom.endTop[i] {
			edge := left + (right-left)*progress
			fills = append(fills, ui.Rect{
				X: r.X + min(left, edge), Y: r.Y + geom.top[i], H: geom.height[i],
				W: max(left, edge) - min(left, edge),
			})
		}
	}
	p.TextLayoutColors(geom.layout, r.X, r.Y, rest, colors)
	for _, fill := range fills {
		p.Clip(fill, 0, func() { p.TextLayout(geom.layout, r.X, r.Y, sung) })
	}
}

// Glide scrolls the lyrics to the line sung, as a critically damped
// spring, as ScrollTo's would. ScrollTo moves the offset in every frame,
// and MyGo builds the view again in the frame after each that moved it,
// and its spring creeps over the last pixel for half a second: with a line
// following another every second or two, most of a song. So the offset
// goes to the line at once, in one frame, and the lines are held back by
// what the glide has still to go, its lag, which settles to nothing within
// half a pixel.
type Glide struct {
	on bool
	// The lag t after start: (a + b·t)·e^(−ωt), in DIPs.
	a, b  float64
	start time.Time
	// The offset it goes to, set in the next frame (pending), with the lag
	// that holds the lines back from it: the layout of the frame that
	// chose it takes the offset too, the lines built without the lag.
	target  float32
	pending bool
	set     float32 // the offset it set
}

// lyricOmega is the spring's ω: a line or two away, it comes within half a
// pixel in about 800 ms.
const lyricOmega = 10

// NewGlide returns a glide at rest at offset, so that a change of layout is
// not taken for the listener scrolling.
func NewGlide(offset float32) Glide { return Glide{set: offset} }

// at returns the lag at now, and how fast it changes, in DIPs a second.
func (g *Glide) at(now time.Time) (lag, v float64) {
	if !g.on {
		return 0, 0
	}
	t := now.Sub(g.start).Seconds()
	e := math.Exp(-lyricOmega * t)
	return (g.a + g.b*t) * e, (g.b - lyricOmega*(g.a+g.b*t)) * e
}

// To scrolls s to target from the next frame, gliding from where it
// shows, at the speed it went if it was on its way.
func (g *Glide) To(c *ui.Context, s *ui.ScrollState, target float32) {
	now := c.Now()
	lag, v := g.at(now)
	shown := float64(s.Y) + lag
	g.target, g.pending = target, true
	g.on = !c.Preferences().ReduceMotion
	g.start, g.a = now, shown-float64(target)
	g.b = v + lyricOmega*g.a
	c.AnimationFrame()
}

// Step returns the lag of the lines in this frame, and asks for the next
// while there is one. The listener scrolling stops the glide where it
// shows, and step reports it: the offset moved from the one it set, other
// than by the lyrics growing shorter under it.
func (g *Glide) Step(c *ui.Context, s *ui.ScrollState) (lag float32, scrolled bool) {
	if g.pending {
		s.Y, g.set, g.pending = g.target, g.target, false
	}
	moved := s.Y != g.set
	scrolled = moved && !(s.Y == s.MaxY && g.set > s.MaxY)
	if !g.on {
		g.set = s.Y
		return 0, scrolled
	}
	at, v := g.at(c.Now())
	if moved {
		// The offset takes what showed.
		s.Y, g.on = max(0, min(s.Y+float32(at), s.MaxY)), false
		g.set = s.Y
		return 0, scrolled
	}
	if math.Abs(at) < 0.5 && math.Abs(v) < 20 {
		g.on = false
		return 0, false
	}
	c.AnimationFrame()
	return float32(at), false
}

// QuietFaded is how much of the lyrics shows under a hot comment.
const QuietFaded = 0.06

// lyricBlurLevel is how strongly the lines other than the one sung blur,
// 0 to 1: 0.5 as the effect was designed.
const lyricBlurLevel float32 = 0.5

// QuietUnder fades e, the lyrics, under a hot comment as far in as dim,
// and hides it once the comment is all in.
func QuietUnder(e ui.Element, dim float32) ui.Element {
	if dim > 0.98 {
		e.Invisible()
	} else if dim > 0.01 {
		e.Opacity(1 - (1-QuietFaded)*dim)
	}
	return e
}

// Now Playing's glow (settings.NpLight), kept as faint as iOS keeps its
// light: what is lit reads by the dark around it, and little more is added.
// The line sung has a soft aura as far as it has been sung, and a word held
// for a second or more swells and settles, as Apple Music's do.

// How strongly a line sung glows, and how far a word held swells, in the
// alpha of their light.
const (
	lineAura  = 0.62 // a line
	wordSwell = 0.45 // a word held, at the height of it
)

// wordHeld returns how much word wd swells at pos, from 0: as AMLL, which
// follows Apple Music's lyrics, has it. Only a word held a second or more
// does, the more the longer it is held, and the last of a line the most: up
// as it begins, and back to nothing by its end, so that a line at rest and
// the many short words of one have no swell at all.
func wordHeld(wd lyrics.Word, last bool, pos time.Duration) float32 {
	held := (wd.End - wd.Start).Seconds()
	if held < 1 {
		return 0
	}
	v := held / 3
	if v > 1 {
		v = math.Sqrt(v)
	} else {
		v = v * v * v
	}
	v *= 0.5
	span := held
	if last {
		v *= 1.5
		span *= 1.2
	}
	t := (pos - wd.Start).Seconds() / span
	if t <= 0 || t >= 1 {
		return 0
	}
	// Quickly up to the middle, and slowly down.
	if t < 0.5 {
		u := 1 - t*2
		return float32(min(v, 0.8) * (1 - u*u))
	}
	u := (t - 0.5) * 2
	return float32(min(v, 0.8) * (1 - u*u*(3-2*u)))
}

// glowGain is how far the listener has turned the glow up, 1 as it was tuned.
func (l Lyrics) glowGain() float32 { return float32(l.Settings.GlowLevel) * 2 }

// glows reports whether Now Playing lights the line sung.
func (l Lyrics) glows() bool { return l.Settings.NpLight && l.glowGain() > 0.01 }

// lineGlow is the line sung again in light, blurred around it, as far as it
// has been sung where it has words: those to come are left out of it, for
// nothing to glow ahead of the singer. A word's color keeps a little alpha:
// at none it would fall back to the color of the text around it, in full, as
// a span does.
func (l Lyrics) lineGlow(c *ui.Context, line lyrics.Line, pos time.Duration, st LinesStyle) {
	gain := l.glowGain()
	aura := lineAura * gain
	var glow ui.Element
	// Words without their own times, as LRC lyrics spread over the line,
	// glow as the line does rather than on estimates.
	if len(line.Words) > 0 && line.Timed {
		if pos < line.Words[0].Start {
			return
		}
		glow = ui.RichText(c.Key("glow")).Children(func() {
			for wi, wd := range line.Words {
				if pos < wd.Start {
					// Words to come keep a little alpha, so that the glow's
					// text is as wide as the line and stays on the words
					// where the lyrics are centered.
					for ; wi < len(line.Words); wi++ {
						ui.Text(c.Key(wi), line.Words[wi].Text).TextColor(l.Glow.Alpha(0.02))
					}
					break
				}
				// The word being sung lights as far as it is sung, and
				// does not vanish as it begins, so that the glow moves on
				// with the words rather than a word behind them.
				v := aura * (0.3 + 0.7*wd.Progress(pos))
				if line.Timed {
					v += wordSwell * gain * wordHeld(wd, wi == len(line.Words)-1, pos)
				}
				ui.Text(c.Key(wi), wd.Text).TextColor(l.Glow.Alpha(max(min(v, 1), 0.02)))
			}
		})
	} else {
		glow = ui.Text(c.Key("glow"), line.Text).TextColor(l.Glow.Alpha(max(min(aura, 1), 0.02)))
	}
	glow.Absolute().Top(0).Left(0).Right(0).Font(st.Font).FontSize(st.Size).FontWeight(st.Weight).LineHeight(st.LineHeight).LetterSpacing(-0.4).
		Blur(st.Size * 0.22).PassThrough()
	if st.Center {
		glow.TextAlign(ui.Center)
	}
}
