package lyricsui

import (
	"strings"
	"unicode/utf16"

	"github.com/egoist/mygo/ui"

	"lilt/internal/media/lyrics"
)

// Keep only enough retained text for the current and outgoing lyric blocks,
// including the taskbar's initial and compact font sizes.
// Position and word brightness never enter these caches.
const lyricLayoutCacheLimit = 16

type lyricLayoutKey struct {
	text  string
	font  ui.Font
	shape ui.TextShape
	color ui.Color
}

type lyricLayoutEntry struct {
	key    lyricLayoutKey
	layout *ui.TextLayout
}

type lyricLayoutCache struct {
	entries [lyricLayoutCacheLimit]lyricLayoutEntry
	count   int
}

func (cache *lyricLayoutCache) get(key lyricLayoutKey) *ui.TextLayout {
	for i := 0; i < cache.count; i++ {
		if cache.entries[i].key == key {
			entry := cache.entries[i]
			copy(cache.entries[1:i+1], cache.entries[:i])
			cache.entries[0] = entry
			return entry.layout
		}
	}
	layout := ui.ShapeRichTextWith([]ui.Span{{Text: key.text, Color: key.color}}, key.font, key.shape)
	copy(cache.entries[1:], cache.entries[:lyricLayoutCacheLimit-1])
	cache.entries[0] = lyricLayoutEntry{key: key, layout: layout}
	cache.count = min(cache.count+1, lyricLayoutCacheLimit)
	return layout
}

func retainedLyricText(c *ui.Context, text string, font ui.Font, shape ui.TextShape, color ui.Color) *ui.TextLayout {
	cache := ui.Local(c.Root(), "lyric-text-layouts", func() lyricLayoutCache { return lyricLayoutCache{} })
	return cache.get(lyricLayoutKey{text: text, font: font, shape: shape, color: color})
}

type lyricWordGeometry struct {
	texts               []string
	layout              *ui.TextLayout
	left, right         []float32
	top, endTop, height []float32
}

// sweepWordFill is the part of word i already sung, in layout coordinates: a
// word that has just started or finished has none, and one that wraps does
// not sweep (its carets sit on different lines) but turns whole instead.
func sweepWordFill(g *lyricWordGeometry, i int, progress float32) (ui.Rect, bool) {
	if g == nil || i < 0 || i >= len(g.left) || progress <= 0 || progress >= 1 {
		return ui.Rect{}, false
	}
	left, right := g.left[i], g.right[i]
	if left == right || g.top[i] != g.endTop[i] {
		return ui.Rect{}, false
	}
	// Right-to-left words sweep from their right edge.
	edge := left + (right-left)*progress
	return ui.Rect{X: min(left, edge), Y: g.top[i], W: max(left, edge) - min(left, edge), H: g.height[i]}, true
}

// paintSweptLyricWords paints a timed line as QQ Music does: words already
// sung keep the sung colour, words not yet sung the rest colour, and the word
// being sung is clipped to its elapsed width, so the colour crosses the glyph
// gradually instead of flipping the whole word at its start.
func paintSweptLyricWords(p *ui.Painter, layout *ui.TextLayout, x, y float32, color ui.Color, colors []ui.Color, fills []ui.Rect, sung ui.Color) {
	if layout == nil {
		return
	}
	p.TextLayoutColors(layout, x, y, color, colors)
	for _, fill := range fills {
		r := ui.Rect{X: fill.X + x, Y: fill.Y + y, W: fill.W, H: fill.H}
		p.Clip(r, 0, func() { p.TextLayout(layout, x, y, sung) })
	}
}

func (g *lyricWordGeometry) matches(words []lyrics.Word) bool {
	if g == nil || len(g.texts) != len(words) {
		return false
	}
	for i, word := range words {
		if g.texts[i] != word.Text {
			return false
		}
	}
	return true
}

type lyricWordLayoutKey struct {
	font       ui.Font
	shape      ui.TextShape
	singleLine bool
	spacing    float32
}

type lyricWordLayoutEntry struct {
	key      lyricWordLayoutKey
	geometry *lyricWordGeometry
}

type lyricWordLayoutCache struct {
	entries [lyricLayoutCacheLimit]lyricWordLayoutEntry
	count   int
}

func (cache *lyricWordLayoutCache) get(words []lyrics.Word, key lyricWordLayoutKey) *lyricWordGeometry {
	for i := 0; i < cache.count; i++ {
		entry := cache.entries[i]
		if entry.key == key && entry.geometry.matches(words) {
			copy(cache.entries[1:i+1], cache.entries[:i])
			cache.entries[0] = entry
			return entry.geometry
		}
	}
	g := &lyricWordGeometry{texts: make([]string, len(words))}
	spans := make([]ui.Span, len(words))
	for i, word := range words {
		g.texts[i] = word.Text
		text := word.Text
		if key.singleLine {
			text = taskbarLyricSingleLine(text)
		}
		spans[i] = ui.Span{Text: text, LetterSpacing: key.spacing}
	}
	// Keep the full sentence together so shaping across word boundaries,
	// including ligatures and bidirectional text, is unchanged.
	g.layout = ui.ShapeRichTextWith(spans, key.font, key.shape)
	g.left, g.right = make([]float32, len(words)), make([]float32, len(words))
	g.top, g.endTop = make([]float32, len(words)), make([]float32, len(words))
	g.height = make([]float32, len(words))
	units := 0
	for i, span := range spans {
		start := g.layout.Caret(units)
		for _, r := range span.Text {
			units += utf16.RuneLen(r)
		}
		end := g.layout.Caret(units)
		g.left[i], g.right[i] = start.X, end.X
		g.top[i], g.endTop[i], g.height[i] = start.Y, end.Y, start.H
	}
	copy(cache.entries[1:], cache.entries[:lyricLayoutCacheLimit-1])
	cache.entries[0] = lyricWordLayoutEntry{key: key, geometry: g}
	cache.count = min(cache.count+1, lyricLayoutCacheLimit)
	return g
}

func retainedLyricWords(c *ui.Context, words []lyrics.Word, font ui.Font, shape ui.TextShape, singleLine bool) *lyricWordGeometry {
	return retainedSpacedLyricWords(c, words, font, shape, singleLine, 0)
}

func retainedSpacedLyricWords(c *ui.Context, words []lyrics.Word, font ui.Font, shape ui.TextShape, singleLine bool, spacing float32) *lyricWordGeometry {
	cache := ui.Local(c.Root(), "lyric-word-layouts", func() lyricWordLayoutCache { return lyricWordLayoutCache{} })
	return cache.get(words, lyricWordLayoutKey{font: font, shape: shape, singleLine: singleLine, spacing: spacing})
}

// lyricLinesSample joins a few sung lines for script detection.
func lyricLinesSample(lines []lyrics.Line) string {
	var b strings.Builder
	for _, line := range lines {
		if lyrics.IsCredit(line.Text) {
			continue
		}
		b.WriteString(line.Text)
		b.WriteByte(' ')
		if b.Len() > 160 {
			break
		}
	}
	return b.String()
}

func lyricFamilySamples(pl interface{ Lyrics() ([]lyrics.Line, bool) }) string {
	if pl == nil {
		return ""
	}
	lines, _ := pl.Lyrics()
	return lyricLinesSample(lines)
}

// Player publishes complete replacement slices. Holding the first line keeps
// that publication alive and lets each external window scan its language once.
type lyricTranslationPolicy struct {
	first *lyrics.Line
	count int
	value bool
}

func (cache *lyricTranslationPolicy) get(lines []lyrics.Line, policy func([]lyrics.Line) bool) bool {
	var first *lyrics.Line
	if len(lines) > 0 {
		first = &lines[0]
	}
	if first != cache.first || len(lines) != cache.count {
		cache.first, cache.count, cache.value = first, len(lines), policy(lines)
	} else if first == nil {
		return policy(lines)
	}
	return cache.value
}
