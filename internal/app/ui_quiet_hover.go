package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/ui/base/hoverfx"
)

// The quiet hover behaviour lives in lilt/internal/ui/base/hoverfx, so that the
// page features and the app share one implementation; the app keeps the
// names its views read it by.

const scrollHoverQuiet = hoverfx.ScrollQuiet
const listHoverGlideDuration = hoverfx.ListGlideDuration
const rowHoverRevealDelay = hoverfx.RowRevealDelay
const rowHoverFadeDuration = hoverfx.RowFadeDuration

type hoverGlideTarget = hoverfx.Target

func rowHoverReveal(c *ui.Context, row ui.Element, hovered bool) bool {
	return hoverfx.RowReveal(c, row, hovered)
}

func scrollHoverAllowed(c *ui.Context, container ui.Element, scrollY float32) bool {
	return hoverfx.ScrollAllowed(c, container, scrollY)
}

func quietRowBackground(row ui.Element, p palette, playing, hovered bool) ui.Color {
	return hoverfx.QuietRowBackground(row, p, playing, hovered)
}

func quietHoverTint(p palette) ui.Color {
	return hoverfx.HoverTint(p)
}

func hoverGlide(c *ui.Context, container ui.Element, fill ui.Color, radius float32, duration time.Duration, top, bottom float32) *hoverGlideTarget {
	return hoverfx.Glide(c, container, fill, radius, duration, top, bottom)
}

func glideCoordinate(from, to, remaining float32) float32 {
	return hoverfx.GlideCoordinate(from, to, remaining)
}

func sidebarForeground(b ui.Element, p palette, resting ui.Color, allowHover bool) ui.Color {
	return hoverfx.SidebarForeground(b, p, resting, allowHover)
}

func b2f(b bool) float32 { return hoverfx.BoolFloat(b) }
