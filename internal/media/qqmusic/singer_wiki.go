package qqmusic

import (
	"encoding/xml"
	"fmt"
	"strings"
)

// WikiEntry is one line of an artist's encyclopedia: a label and its value.
type WikiEntry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// WikiMember is one member of a band, with the entries of their profile.
type WikiMember struct {
	Entries []WikiEntry `json:"entries"`
}

// SingerWiki is an artist's encyclopedia, as QQ writes it: their story, the
// facts about them, the members of their group, and their history and awards.
type SingerWiki struct {
	Description string       `json:"description,omitempty"`
	Basic       []WikiEntry  `json:"basic,omitempty"`
	Members     []WikiMember `json:"members,omitempty"`
	Other       []WikiEntry  `json:"other,omitempty"`
	URL         string       `json:"url,omitempty"`
}

// SingerWikiByMID returns the encyclopedia of a singer, by their MID, or nil
// when QQ has none for them.
func SingerWikiByMID(mid string) (*SingerWiki, error) {
	details, err := SingerDetails([]string{mid})
	if err != nil {
		return nil, err
	}
	if len(details) == 0 {
		return nil, nil
	}
	return details[0].WikiPage, nil
}

// ArtistWiki returns an artist's encyclopedia, by their ID.
func ArtistWiki(id int64) (*SingerWiki, error) {
	mid := artistMID(id)
	if mid == "" {
		// An artist seen in a list QQ did not register a MID for: their
		// detail names it.
		profile, err := ArtistDetail(id)
		if err != nil {
			return nil, err
		}
		mid = profile.Artist.MID
	}
	if mid == "" {
		return nil, fmt.Errorf("qqmusic: artist MID missing for %d", id)
	}
	return SingerWikiByMID(mid)
}

type wikiXML struct {
	Desc  string `xml:"desc"`
	Basic struct {
		Items []wikiItemXML `xml:"item"`
	} `xml:"basic"`
	Group struct {
		Members []struct {
			Items []wikiItemXML `xml:"item"`
		} `xml:"member"`
	} `xml:"group"`
	Other struct {
		Items []wikiItemXML `xml:"item"`
	} `xml:"other"`
}

type wikiItemXML struct {
	Key   string `xml:"key"`
	Value string `xml:"value"`
}

// parseSingerWiki decodes the XML QQ returns in a singer's wiki field, or
// returns nil when it is empty, not XML, or holds nothing to show.
func parseSingerWiki(raw string) *SingerWiki {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var doc wikiXML
	if xml.Unmarshal([]byte(raw), &doc) != nil {
		return nil
	}
	w := &SingerWiki{
		Description: strings.TrimSpace(doc.Desc),
		Basic:       wikiEntries(doc.Basic.Items),
		Other:       wikiEntries(doc.Other.Items),
	}
	for _, m := range doc.Group.Members {
		if entries := wikiEntries(m.Items); len(entries) > 0 {
			w.Members = append(w.Members, WikiMember{Entries: entries})
		}
	}
	if w.Description == "" && len(w.Basic) == 0 && len(w.Members) == 0 && len(w.Other) == 0 {
		return nil
	}
	return w
}

func wikiEntries(items []wikiItemXML) []WikiEntry {
	out := make([]WikiEntry, 0, len(items))
	for _, item := range items {
		key, value := strings.TrimSpace(item.Key), strings.TrimSpace(item.Value)
		if key == "" || value == "" {
			continue
		}
		out = append(out, WikiEntry{Key: key, Value: value})
	}
	return out
}
