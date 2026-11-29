package pages

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"lilt/internal/media/qqmusic"
)

// stackRoom is the width a page needs to fan the covers of its first songs
// beside its heading: a narrow window shows the heading alone.
const stackRoom = 1100

// CoverStack fans the covers of a playlist's first three songs beside what
// it says, and spreads them under the pointer. A song of an album already
// shown adds no cover, and less than three distinct covers shows nothing.
func CoverStack(c *ui.Context, d Deps, pl *qqmusic.Playlist) {
	CoverStackTracks(c, d, pl.Tracks)
}

// CoverStackTracks fans the covers of a list's first three songs beside
// what it says, and spreads them under the pointer.
func CoverStackTracks(c *ui.Context, d Deps, tracks []qqmusic.Track) {
	if w, _ := c.Size(); w < stackRoom {
		return
	}
	urls := stackCovers(tracks)
	if len(urls) < 3 {
		return
	}
	stack := ui.Box(c.Key("stack")).Size(204, 164).Shrink(0).AlignSelf(ui.Center).Label("歌单中的封面")
	fanned := stack.Hovered()
	spring := ui.Animation{Spring: ui.SpringOptions{Duration: 460 * time.Millisecond, Bounce: 0.18}}
	stack.Children(func() {
		for i := 2; i >= 0; i-- {
			k := float32(i)
			pose := ui.Pose{Rotate: -6 * k, X: -20 * k}
			if fanned {
				pose = ui.Pose{Rotate: -11 * k, X: -36 * k, Y: -4 * k}
			}
			cov := ui.Box(c.Key(i)).Absolute().Right(0).Top(16).Size(132, 132).Radius(14).
				Opacity(1-0.14*k).Shadow(0, 10, 22, -6, d.Palette.CardShade)
			cov.AnimatePose(pose, spring)
			cov.Children(func() { CoverFill(c, d.Art, d.Palette, urls[i], 240, 14) })
		}
	})
}

// stackCovers returns the covers of a list's first songs, one per album,
// up to three.
func stackCovers(tracks []qqmusic.Track) []string {
	var urls []string
	for i := range tracks {
		url := tracks[i].Album.PicURL
		if url == "" || slices.Contains(urls, url) {
			continue
		}
		urls = append(urls, url)
		if len(urls) == 3 {
			break
		}
	}
	return urls
}
