package pages

import (
	"testing"

	"lilt/internal/media/qqmusic"
)

// An artist's header keeps the facts it lists, in that order, and leaves the
// rest to their details.
func TestHeaderFacts(t *testing.T) {
	entries := []qqmusic.WikiEntry{
		{Key: "主要成就", Value: "金曲奖"},
		{Key: "职业", Value: "歌手"},
		{Key: "出生日期", Value: "1969-08-08"},
		{Key: "国籍", Value: "中国"},
		{Key: "外文名", Value: "Faye Wong"},
	}
	got := headerFacts(entries)
	want := []string{"外文名", "国籍", "职业", "出生日期"}
	if len(got) != len(want) {
		t.Fatalf("headerFacts = %+v", got)
	}
	for i, key := range want {
		if got[i].Key != key {
			t.Errorf("headerFacts[%d] = %q, want %q", i, got[i].Key, key)
		}
	}
	if none := headerFacts([]qqmusic.WikiEntry{{Key: "代表作", Value: "歌"}}); len(none) != 0 {
		t.Errorf("headerFacts with no listed fact = %+v", none)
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
