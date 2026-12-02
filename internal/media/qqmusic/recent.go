package qqmusic

import (
	"strconv"
	"time"
)

// RecentPlay is a song the listener played recently, and how often they did.
type RecentPlay struct {
	Track
	Count    int
	LastTime int64
}

// PlayRecently lists the songs the signed-in listener played recently,
// newest first, with their play counts. QQ keeps them for the account in the
// cloud, on the signed musicus channel the desktop client uses.
func PlayRecently() ([]RecentPlay, error) {
	s, err := activeSession()
	if err != nil {
		return nil, err
	}
	if s.MusicKey == "" {
		return nil, ErrLoginRequired
	}
	var reply struct {
		Data struct {
			SongList []struct {
				Track    object `json:"track"`
				Count    int    `json:"listenCnt"`
				LastTime int64  `json:"lastTime"`
			} `json:"songList"`
		} `json:"data"`
	}
	param := map[string]any{"requestCnt": 2500, "type": 2, "updateTime": 0}
	if err := rpcSigned("music.musicasset.PlayRecentlyRead", "GetPlayRecentlyInfo", param, authenticatedComm(s), &reply); err != nil {
		return nil, err
	}
	plays := make([]RecentPlay, 0, len(reply.Data.SongList))
	tracks := make([]Track, 0, len(reply.Data.SongList))
	for _, item := range reply.Data.SongList {
		tr := parseTrack(item.Track)
		if tr.ID > 0 || tr.MID != "" {
			plays = append(plays, RecentPlay{Track: tr, Count: item.Count, LastTime: item.LastTime})
			tracks = append(tracks, tr)
		}
	}
	RememberTracks(tracks)
	return plays, nil
}

// ReportPlayRecently records that a song started playing for the signed-in
// listener, as the desktop client syncs it to other devices. Signed out it
// does nothing.
func ReportPlayRecently(songID int64) error {
	s, err := activeSession()
	if err != nil {
		return err
	}
	if s.MusicKey == "" {
		return nil
	}
	param := map[string]any{"data": []map[string]any{{
		"id":        strconv.FormatInt(songID, 10),
		"lastTime":  time.Now().Unix(),
		"listenCnt": 1,
		"type":      2,
	}}}
	return rpcSigned("music.musicasset.PlayRecentlyWrite", "ReportPlayRecentlyInfo", param, authenticatedComm(s), nil)
}
