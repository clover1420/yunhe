package qqmusic

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Following a singer goes through the concern service, which follows with
// opertype 0 and unfollows with 1, and reads the status with opertype 5.
func TestFollowArtistUsesConcernService(t *testing.T) {
	followed := false
	var ops []float64
	mediaRegistry.Lock()
	mediaRegistry.artists[7] = Artist{ID: 7, MID: "mid-7", Name: "A"}
	mediaRegistry.Unlock()
	t.Cleanup(func() {
		mediaRegistry.Lock()
		delete(mediaRegistry.artists, 7)
		mediaRegistry.Unlock()
	})
	withQQServer(t, func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Req struct {
				Module, Method string
				Param          map[string]any
			} `json:"req_0"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		switch request.Req.Method {
		case "cgi_qry_concern_status":
			if request.Req.Module != "Concern.ConcernSystemServer" {
				t.Errorf("module = %q", request.Req.Module)
			}
			if request.Req.Param["opertype"] != float64(5) {
				t.Errorf("status opertype = %v", request.Req.Param["opertype"])
			}
			status := 0
			if followed {
				status = 1
			}
			rpcReply(w, map[string]any{"map_singer_status": map[string]any{"mid-7": status}})
		case "cgi_concern_user_v2":
			if request.Req.Module != "Concern.ConcernSystemServer" {
				t.Errorf("module = %q", request.Req.Module)
			}
			info, _ := request.Req.Param["userinfo"].(map[string]any)
			if info["userid"] != "mid-7" || info["usertype"] != float64(1) {
				t.Errorf("userinfo = %v", info)
			}
			op, _ := request.Req.Param["opertype"].(float64)
			ops = append(ops, op)
			followed = op == 0
			rpcReply(w, map[string]any{})
		default:
			t.Errorf("unexpected method %q", request.Req.Method)
			rpcReply(w, map[string]any{})
		}
	})
	setSession(Session{MusicID: "10001", MusicKey: "key", EncryptUin: "euin", LoginType: 2})

	if err := FollowArtist(7, true); err != nil {
		t.Fatal(err)
	}
	if len(ops) != 1 || ops[0] != 0 {
		t.Errorf("follow sent opertype %v", ops)
	}
	if err := FollowArtist(7, false); err != nil {
		t.Fatal(err)
	}
	if len(ops) != 2 || ops[1] != 1 {
		t.Errorf("unfollow sent opertype %v", ops)
	}
}

// ArtistFollowed reads the concern service's status map for the artist MID.
func TestArtistFollowedReadsStatus(t *testing.T) {
	requests := 0
	withQQServer(t, func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Req struct {
				Module, Method string
				Param          map[string]any
			} `json:"req_0"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		requests++
		if request.Req.Module != "Concern.ConcernSystemServer" || request.Req.Method != "cgi_qry_concern_status" {
			t.Errorf("unexpected %s/%s", request.Req.Module, request.Req.Method)
		}
		info, _ := request.Req.Param["vec_userinfo"].([]any)
		if len(info) != 1 {
			t.Fatalf("vec_userinfo = %v", request.Req.Param["vec_userinfo"])
		}
		rpcReply(w, map[string]any{"map_singer_status": map[string]any{"mid-7": 1}})
	})
	setSession(Session{MusicID: "10001", MusicKey: "key", EncryptUin: "euin", LoginType: 2})

	followed, err := ArtistFollowed("mid-7")
	if err != nil {
		t.Fatal(err)
	}
	if !followed {
		t.Error("followed = false")
	}
	if requests != 1 {
		t.Errorf("requests = %d", requests)
	}
}

// Signed out, following reports that the listener must sign in.
func TestFollowArtistSignedOut(t *testing.T) {
	withQQServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("signed-out follow sent a request")
		rpcReply(w, map[string]any{})
	})
	setSession(Session{})
	if err := FollowArtist(7, true); err == nil {
		t.Error("signed-out follow returned nil")
	}
}
