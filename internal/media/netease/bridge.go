package netease

import (
	"strconv"
	"strings"

	"lilt/internal/media/qqmusic"
)

// NetEase entities are shown with negative IDs, keeping them apart from QQ
// Music's positive IDs in the player, caches and likes.

// NativeID turns an ID shown for a NetEase entity back into its own.
func NativeID(id int64) int64 {
	if id < 0 {
		return -id
	}
	return id
}

// ToTrack converts a NetEase track to the shape the player and pages use.
func ToTrack(t Track) qqmusic.Track {
	out := qqmusic.Track{
		ID:          -t.ID,
		Name:        t.Name,
		Album:       ToAlbum(t.Album),
		Duration:    t.Duration,
		Alias:       t.Alias,
		Reason:      t.Reason,
		ProgramID:   0,
		Description: t.Description,
	}
	for _, a := range t.Artists {
		out.Artists = append(out.Artists, qqmusic.Artist{ID: -a.ID, Name: a.Name})
	}
	if t.Privilege != nil {
		out.Privilege = &qqmusic.Privilege{ID: -t.Privilege.ID, St: t.Privilege.St, Pl: t.Privilege.Pl}
	}
	// Fee 1 is a VIP song; a paid album (4) cannot play in full without it.
	if t.Fee == 1 || t.Fee == 4 {
		out.Fee = 1
	}
	if t.Fee == 4 {
		out.Pay = &qqmusic.Pay{PayPlay: 1}
	}
	if !t.Playable() {
		if out.Privilege == nil {
			out.Privilege = &qqmusic.Privilege{St: 0, Pl: 0}
		} else {
			out.Privilege.St, out.Privilege.Pl = 0, 0
		}
	}
	return out
}

// ToTracks converts a page of NetEase tracks.
func ToTracks(tracks []Track) []qqmusic.Track {
	if tracks == nil {
		return nil
	}
	out := make([]qqmusic.Track, len(tracks))
	for i, t := range tracks {
		out[i] = ToTrack(t)
	}
	return out
}

// ToAlbum converts a NetEase album.
func ToAlbum(a Album) qqmusic.Album {
	return qqmusic.Album{ID: -a.ID, Name: a.Name, PicURL: coverURL(a.PicURL)}
}

// coverURL asks NetEase for a cover large enough for the player and pages.
func coverURL(raw string) string {
	if raw == "" {
		return ""
	}
	raw = strings.Replace(raw, "http://", "https://", 1)
	if i := strings.IndexByte(raw, '?'); i >= 0 {
		raw = raw[:i]
	}
	return raw
}

// ToPlaylist converts a NetEase playlist.
func ToPlaylist(p Playlist) qqmusic.Playlist {
	out := qqmusic.Playlist{
		ID:          -p.ID,
		Name:        p.Name,
		CoverURL:    coverURL(p.Cover()),
		Description: p.Description,
		PlayCount:   p.PlayCount,
		TrackCount:  p.TrackCount,
		UpdateFreq:  p.UpdateFreq,
		SpecialType: p.SpecialType,
		Privacy:     p.Privacy,
		Tracks:      ToTracks(p.Tracks),
	}
	out.Creator.UserID = p.Creator.UserID
	out.Creator.Nickname = p.Creator.Nickname
	for _, t := range p.TrackIDs {
		out.TrackIDs = append(out.TrackIDs, struct {
			ID int64 `json:"id"`
		}{ID: -t.ID})
	}
	for _, line := range p.Preview {
		out.Preview = append(out.Preview, qqmusic.ChartLine{First: line.First, Second: line.Second})
	}
	return out
}

// ToPlaylists converts NetEase playlists.
func ToPlaylists(lists []Playlist) []qqmusic.Playlist {
	if lists == nil {
		return nil
	}
	out := make([]qqmusic.Playlist, len(lists))
	for i, p := range lists {
		out[i] = ToPlaylist(p)
	}
	return out
}

// ToUser converts a NetEase user.
func ToUser(u User) qqmusic.User {
	return qqmusic.User{
		UserID: u.UserID, Nickname: u.Nickname, AvatarURL: u.AvatarURL,
		Signature: u.Signature, Followeds: u.Followeds, Follows: u.Follows,
	}
}

// ToProfile converts who is signed in.
func ToProfile(p *Profile) *qqmusic.Profile {
	if p == nil {
		return nil
	}
	return &qqmusic.Profile{UserID: p.UserID, Nickname: p.Nickname, AvatarURL: p.AvatarURL}
}

// ToComment converts a NetEase comment.
func ToComment(c Comment) qqmusic.Comment {
	out := qqmusic.Comment{
		ID:         c.ID,
		Content:    c.Content,
		Time:       c.Time,
		LikedCount: c.LikedCount,
		Liked:      c.Liked,
	}
	out.User.ID = c.User.ID
	out.User.Nickname = c.User.Nickname
	out.User.AvatarURL = c.User.AvatarURL
	out.IPLocation.Location = c.IPLocation.Location
	for _, r := range c.BeReplied {
		reply := struct {
			User    struct{ Nickname string }
			Content string
		}{Content: r.Content}
		reply.User.Nickname = r.User.Nickname
		out.BeReplied = append(out.BeReplied, reply)
	}
	return out
}

// ToComments converts a page of NetEase comments.
func ToComments(c *Comments) *qqmusic.Comments {
	if c == nil {
		return nil
	}
	out := &qqmusic.Comments{Total: c.Total, More: c.More}
	for _, cm := range c.Hot {
		out.Hot = append(out.Hot, ToComment(cm))
	}
	for _, cm := range c.Latest {
		out.Latest = append(out.Latest, ToComment(cm))
	}
	return out
}

// ToStream converts a NetEase stream, keeping only levels the player's cache
// and quality settings know.
func ToStream(s *Stream) *qqmusic.Stream {
	if s == nil {
		return nil
	}
	return &qqmusic.Stream{
		URL:   s.URL,
		Size:  s.Size,
		Type:  s.Type,
		Level: streamLevel(s.Level),
		Gain:  s.Gain,
		Peak:  s.Peak,
	}
}

func streamLevel(level string) string {
	switch level {
	case "jymaster", "sky":
		return "master"
	}
	for _, known := range qqmusic.Levels {
		if level == known {
			return level
		}
	}
	return "standard"
}

// ThreadID is the comment thread a shown track ID names.
func ThreadID(trackID int64) string {
	return "R_SO_4_" + strconv.FormatInt(NativeID(trackID), 10)
}
