package appui

import (
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
)

const (
	japaneseFamilies = `"Yu Gothic UI", "Meiryo", "Hiragino Sans", "Noto Sans CJK JP", "Noto Sans JP"`
	koreanFamilies   = `"Malgun Gothic", "Apple SD Gothic Neo", "Noto Sans CJK KR", "Noto Sans KR"`
)

// musicScript returns ja for text containing kana, ko for Hangul, or "" otherwise.
func musicScript(text string) string {
	hasHan, hasKana, hasHangul := false, false, false
	for _, r := range text {
		switch {
		case unicode.In(r, unicode.Hiragana, unicode.Katakana):
			hasKana = true
		case unicode.In(r, unicode.Hangul):
			hasHangul = true
		case unicode.Is(unicode.Han, r):
			hasHan = true
		}
	}
	switch {
	case hasKana:
		return "ja"
	case hasHangul && !hasHan:
		return "ko"
	}
	return ""
}

// LanguageFamily picks a CJK family suited to text when it is Japanese or
// Korean, keeping fallback for other scripts and Han-only text.
func LanguageFamily(text, fallback string) string {
	switch musicScript(text) {
	case "ja":
		return japaneseFamilies + ", " + fallback
	case "ko":
		return koreanFamilies + ", " + fallback
	}
	return fallback
}

// MusicFamily picks a family for a music title or artist name.
func MusicFamily(c *ui.Context, text string) string {
	return LanguageFamily(text, c.Theme().Font)
}

// MusicText renders a song or artist name with a family matching its script.
func MusicText(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).Font(MusicFamily(c, text))
}

// MusicSpan applies a matching music family to a span's text.
func MusicSpan(c *ui.Context, s ui.Span) ui.Span {
	if s.Font == "" {
		s.Font = MusicFamily(c, s.Text)
	}
	return s
}

// MusicRichText builds rich text from spans with per-span music families.
func MusicRichText(c *ui.Context, spans ...ui.Span) ui.Element {
	for i := range spans {
		spans[i] = MusicSpan(c, spans[i])
	}
	return ui.RichText(c, spans...)
}

// LyricsFamily chooses the lyric family: the listener's chosen font, or a
// script-matched family for Japanese and Korean lyrics.
func LyricsFamily(chosen, fallback string, samples ...string) string {
	if chosen != "" {
		return chosen
	}
	return LanguageFamily(strings.Join(samples, " "), fallback)
}
