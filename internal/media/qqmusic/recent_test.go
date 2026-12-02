package qqmusic

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Recent plays answer with each song nested under track, and the page reads
// them as songs, newest first.
func TestPlayRecentlySongsReadsTrackItems(t *testing.T) {
	withQQServer(t, func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Comm map[string]any `json:"comm"`
			Req  struct {
				Module, Method string
				Param          map[string]any
			} `json:"req_0"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if request.Req.Module != "music.musicasset.PlayRecentlyRead" || request.Req.Method != "GetPlayRecentlyInfo" {
			t.Errorf("wrong RPC: %+v", request.Req)
		}
		if request.Req.Param["type"] != float64(2) || request.Req.Param["updateTime"] != float64(0) || request.Req.Param["requestCnt"] != float64(2500) {
			t.Errorf("wrong params: %+v", request.Req.Param)
		}
		if r.URL.Query().Get("sign") == "" {
			t.Error("recent request is not signed")
		}
		rpcReply(w, map[string]any{"data": map[string]any{"songList": []any{
			map[string]any{"listenCnt": 3, "lastTime": 1796139235, "track": map[string]any{
				"id": 1313993, "mid": "004M3yRr3kOfnS", "name": "好久不见", "interval": 250,
				"singer": []any{map[string]any{"id": 143, "mid": "003Nz2So3XXYek", "name": "陈奕迅"}},
				"album":  map[string]any{"id": 31526, "mid": "003yQidc3s7P65", "name": "认了吧"},
				"file":   map[string]any{"media_mid": "003F61X945THrw", "size_128mp3": 4010096},
			}},
		}}})
	})
	setSession(Session{MusicID: "748883120", MusicKey: "Q_H_L_test"})
	plays, err := PlayRecently()
	if err != nil {
		t.Fatal(err)
	}
	if len(plays) != 1 {
		t.Fatalf("plays: %+v", plays)
	}
	s := plays[0].Track
	if s.ID != 1313993 || s.MID != "004M3yRr3kOfnS" || s.Name != "好久不见" || s.Duration != 250000 {
		t.Fatalf("song: %+v", s)
	}
	if len(s.Artists) != 1 || s.Artists[0].Name != "陈奕迅" || s.Album.ID != 31526 || s.Album.Name != "认了吧" {
		t.Fatalf("song details: %+v", s)
	}
	if plays[0].Count != 3 || plays[0].LastTime != 1796139235 {
		t.Fatalf("play count: %+v", plays[0])
	}
}

// ReportPlayRecently sends the started song as the desktop client does.
func TestReportPlayRecentlySendsPlayedSong(t *testing.T) {
	withQQServer(t, func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Comm map[string]any `json:"comm"`
			Req  struct {
				Module, Method string
				Param          map[string]any
			} `json:"req_0"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if request.Req.Module != "music.musicasset.PlayRecentlyWrite" || request.Req.Method != "ReportPlayRecentlyInfo" {
			t.Errorf("wrong RPC: %+v", request.Req)
		}
		rows, _ := request.Req.Param["data"].([]any)
		if len(rows) != 1 {
			t.Fatalf("data: %+v", request.Req.Param)
		}
		row, _ := rows[0].(map[string]any)
		if row["id"] != "1313993" || row["listenCnt"] != float64(1) || row["type"] != float64(2) {
			t.Errorf("row: %+v", row)
		}
		if last, _ := row["lastTime"].(float64); last <= 0 {
			t.Errorf("lastTime: %v", row["lastTime"])
		}
		rpcReply(w, map[string]any{"ret": 0})
	})
	setSession(Session{MusicID: "748883120", MusicKey: "Q_H_L_test"})
	if err := ReportPlayRecently(1313993); err != nil {
		t.Fatal(err)
	}
}

// Signed out, recent plays never contact the service.
func TestPlayRecentlySongsSignedOut(t *testing.T) {
	withQQServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("recent plays requested while signed out")
	})
	if _, err := PlayRecently(); err == nil {
		t.Fatal("signed-out recent plays did not fail")
	}
}
