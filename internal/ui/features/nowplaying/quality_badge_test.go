package nowplaying

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"lilt/internal/media/qqmusic"
)

func TestQualityBadgeUsesActualStreamLevel(t *testing.T) {
	st := &qqmusic.Stream{}
	tt := ui.NewTester(func(c *ui.Context) { qualityBadge(c, st, nil) }, 200, 80)
	for level, label := range map[string]string{
		"standard": "标准",
		"higher":   "较高",
		"exhigh":   "极高",
		"lossless": "无损",
		"hires":    "Hi-Res",
		"master":   "臻品母带",
	} {
		st.Level = level
		tt.Frame()
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("missing %s badge for %s", label, level)
		}
	}
	st.Level = ""
	tt.Frame()
	for _, label := range []string{"标准", "较高", "极高", "无损", "Hi-Res", "臻品母带"} {
		if _, ok := tt.Find(label); ok {
			t.Fatalf("showed %s badge for an unknown level", label)
		}
	}
}
