package pages

import (
	"strings"
	"testing"

	"lilt/internal/media/qqmusic"
)

// An artist's facts sit in their header while they are short, and move to
// the sections under it once they are long.
func TestSplitWikiFacts(t *testing.T) {
	entries := []qqmusic.WikiEntry{
		{Key: "国籍", Value: "中国"},
		{Key: "主要成就", Value: strings.Repeat("奖", wikiInlineLimit)},
		{Key: "代表作", Value: strings.Repeat("歌", wikiInlineLimit+1)},
	}
	inline, long := splitWikiFacts(entries)
	if len(inline) != 2 || inline[0].Key != "国籍" || inline[1].Key != "主要成就" {
		t.Errorf("inline = %+v", inline)
	}
	if len(long) != 1 || long[0].Key != "代表作" {
		t.Errorf("long = %+v", long)
	}
}

// A member is named by their own name entry.
func TestMemberName(t *testing.T) {
	entries := []qqmusic.WikiEntry{
		{Key: "职业", Value: "歌手"},
		{Key: "中文名", Value: "甲"},
	}
	if key, value := memberName(entries); key != "中文名" || value != "甲" {
		t.Errorf("memberName = %q, %q", key, value)
	}
	if key, _ := memberName([]qqmusic.WikiEntry{{Key: "职业", Value: "歌手"}}); key != "" {
		t.Errorf("memberName with no name = %q", key)
	}
}
