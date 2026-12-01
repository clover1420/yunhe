package qqmusic

import (
	"encoding/json"
	"fmt"
	"testing"
)

// Liked albums read the official album collection service by encrypted UIN.
func TestLikedAlbumsPages(t *testing.T) {
	requests := 0
	fakeLibraryRPC(t, func(method string, param map[string]json.RawMessage) any {
		if method != "GetAlbumFavInfo_v2" || string(param["euin"]) != `"fake-encrypted"` || string(param["size"]) != "1" {
			t.Errorf("wrong album page: %s %v", method, param)
		}
		var offset int64
		_ = json.Unmarshal(param["offset"], &offset)
		if offset != int64(requests) {
			t.Errorf("offset = %d", offset)
		}
		requests++
		return map[string]any{"total": 2, "v_list": []any{map[string]any{
			"albumid": requests, "albummid": fmt.Sprintf("AlbumMID%d", requests), "albumname": "Album",
			"pubtime":  1700000000,
			"v_singer": []any{map[string]any{"id": 1, "mid": "singerMID", "name": "Singer"}},
		}}}
	})
	for offset := 0; offset < 2; offset++ {
		albums, more, err := LikedAlbums(1, offset)
		if err != nil || len(albums) != 1 || more != (offset == 0) {
			t.Fatalf("page %d: albums=%+v more=%v err=%v", offset, albums, more, err)
		}
		album := albums[0]
		if album.ID != int64(offset+1) || album.MID != fmt.Sprintf("AlbumMID%d", offset+1) || albumMID(album.ID) != album.MID || album.ArtistNames() != "Singer" || album.PublishTime == 0 {
			t.Fatalf("lost album metadata: %+v", album)
		}
	}
}

// Truncated favorite responses must not be presented as an empty collection.
func TestLikedAlbumsRejectsInvalidData(t *testing.T) {
	setSession(Session{})
	if _, _, err := LikedAlbums(20, 0); err == nil {
		t.Fatal("signed-out album request reached the network")
	}
	for _, response := range []any{
		map[string]any{"total": 1},
		map[string]any{"total": 1, "v_list": []any{map[string]any{}}},
	} {
		fakeLibraryRPC(t, func(string, map[string]json.RawMessage) any { return response })
		if _, _, err := LikedAlbums(20, 0); err == nil {
			t.Errorf("accepted malformed collection: %v", response)
		}
	}
	fakeLibraryRPC(t, func(string, map[string]json.RawMessage) any {
		return map[string]any{"total": 0, "v_list": []any{}}
	})
	if albums, more, err := LikedAlbums(20, 0); err != nil || len(albums) != 0 || more {
		t.Fatalf("rejected empty collection: %v", err)
	}
}

// Album writes use MIDs, avoid redundant mutations and confirm the result after exactly one write.
func TestLikeAlbumWritesAndVerifies(t *testing.T) {
	for _, want := range []bool{true, false} {
		t.Run(fmt.Sprint(want), func(t *testing.T) {
			liked, writes := !want, 0
			fakeLibraryModuleRPC(t, func(module, method string, param map[string]json.RawMessage) any {
				if string(param["v_albumMid"]) != `["AlbumMID"]` {
					t.Error("did not use album MID")
				}
				switch method {
				case "IsAlbumFan":
					if module != "music.musicasset.AlbumFavRead" || param["uin"] != nil {
						t.Errorf("wrong status module: %s %v", module, param)
					}
					return map[string]any{"m_fan": map[string]bool{"AlbumMID": liked}}
				case "FavAlbum", "CancelFavAlbum":
					if module != "music.musicasset.AlbumFavWrite" || string(param["uin"]) != `"10001"` || (method == "FavAlbum") != want {
						t.Errorf("wrong write: %s %s %v", module, method, param)
					}
					writes++
					liked = want
					return map[string]any{"result": 0, "v_failedAlbumId": []int{}, "v_failedAlbumMid": []string{}}
				default:
					t.Errorf("unexpected method %s", method)
					return nil
				}
			})
			for range 2 {
				if err := LikeAlbum("AlbumMID", want); err != nil {
					t.Fatal(err)
				}
			}
			if writes != 1 {
				t.Fatalf("writes = %d", writes)
			}
		})
	}
}

// Unknown status, incomplete write results and failed readback cannot report a successful album mutation.
func TestLikeAlbumRejectsUnconfirmedWrites(t *testing.T) {
	for _, mode := range []string{"unknown", "missing result", "failed album", "unchanged"} {
		t.Run(mode, func(t *testing.T) {
			writes := 0
			fakeLibraryRPC(t, func(method string, _ map[string]json.RawMessage) any {
				if method == "IsAlbumFan" {
					if mode == "unknown" {
						return map[string]any{"m_fan": map[string]bool{}}
					}
					return map[string]any{"m_fan": map[string]bool{"AlbumMID": false}}
				}
				writes++
				if mode == "missing result" {
					return map[string]any{"result": 0}
				}
				failed := []string{}
				if mode == "failed album" {
					failed = append(failed, "AlbumMID")
				}
				return map[string]any{"result": 0, "v_failedAlbumId": []int{}, "v_failedAlbumMid": failed}
			})
			if err := LikeAlbum("AlbumMID", true); err == nil {
				t.Fatal("accepted unconfirmed mutation")
			}
			if mode == "unknown" && writes != 0 || writes > 1 {
				t.Fatalf("writes = %d", writes)
			}
		})
	}
}
