package pages

import (
	"slices"
	"testing"

	"lilt/internal/media/qqmusic"
)

// stackCovers takes the covers of a list's first songs, one per album.
func TestStackCovers(t *testing.T) {
	pl := []qqmusic.Track{
		{Album: qqmusic.Album{PicURL: "a"}},
		{Album: qqmusic.Album{PicURL: "a"}},
		{Album: qqmusic.Album{PicURL: ""}},
		{Album: qqmusic.Album{PicURL: "b"}},
		{Album: qqmusic.Album{PicURL: "c"}},
		{Album: qqmusic.Album{PicURL: "d"}},
	}
	if got := stackCovers(pl); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("stackCovers = %v, want [a b c]", got)
	}
	short := []qqmusic.Track{
		{Album: qqmusic.Album{PicURL: "a"}},
		{Album: qqmusic.Album{PicURL: "a"}},
		{Album: qqmusic.Album{PicURL: "b"}},
	}
	if got := stackCovers(short); len(got) != 2 {
		t.Fatalf("stackCovers = %v, want two covers", got)
	}
}
