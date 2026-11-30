package qqmusic

import (
	"encoding/json"
	"net/http"
	"testing"
)

const singerWikiXML = `<info><id>1</id><desc><![CDATA[一支乐队的故事。]]></desc>` +
	`<basic><item><key><![CDATA[外文名]]></key><value><![CDATA[Band]]></value></item>` +
	`<item><key>国籍</key><value>中国</value></item>` +
	`<item><key>主要成就</key><value>年度乐队</value></item></basic>` +
	`<group><member><item><key>中文名</key><value>甲</value></item>` +
	`<item><key>职业</key><value>歌手</value></item></member></group>` +
	`<other><item><key>从艺历程</key><value>2006 年出道。</value></item>` +
	`<item><key>荣誉记录</key><value>2007 年最佳新人。</value></item></other></info>`

// The wiki QQ writes in a singer's detail is XML: its story, facts, the
// members of a band, and the history and awards are all decoded.
func TestSingerWikiDecoding(t *testing.T) {
	w := parseSingerWiki(singerWikiXML)
	if w == nil {
		t.Fatal("parseSingerWiki returned nil")
	}
	if w.Description != "一支乐队的故事。" {
		t.Errorf("description = %q", w.Description)
	}
	if len(w.Basic) != 3 || w.Basic[0] != (WikiEntry{Key: "外文名", Value: "Band"}) || w.Basic[1].Key != "国籍" {
		t.Errorf("basic = %+v", w.Basic)
	}
	if len(w.Members) != 1 || len(w.Members[0].Entries) != 2 || w.Members[0].Entries[0].Key != "中文名" {
		t.Errorf("members = %+v", w.Members)
	}
	if len(w.Other) != 2 || w.Other[0].Key != "从艺历程" || w.Other[1].Value != "2007 年最佳新人。" {
		t.Errorf("other = %+v", w.Other)
	}

	for _, empty := range []string{"", "W", "<info><basic></basic></info>"} {
		if parseSingerWiki(empty) != nil {
			t.Errorf("parseSingerWiki(%q) = %+v, want nil", empty, parseSingerWiki(empty))
		}
	}
}

// SingerWikiByMID asks for the wiki beside a singer's detail and keeps the
// page QQ wrote.
func TestSingerWikiByMID(t *testing.T) {
	var params map[string]any
	withQQServer(t, func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Req struct {
				Module, Method string
				Param          map[string]any
			} `json:"req_0"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		if request.Req.Module != "music.musichallSinger.SingerInfoInter" || request.Req.Method != "GetSingerDetail" {
			t.Errorf("asked %s/%s", request.Req.Module, request.Req.Method)
		}
		params = request.Req.Param
		rpcReply(w, map[string]any{"singer_list": []any{map[string]any{
			"basic_info": map[string]any{"singer_id": 1, "singer_mid": "s1", "name": "S", "wikiurl": "https://y.qq.com/wiki"},
			"wiki":       singerWikiXML,
		}}})
	})

	w, err := SingerWikiByMID("s1")
	if err != nil || w == nil {
		t.Fatalf("SingerWikiByMID = %+v, %v", w, err)
	}
	if w.URL != "https://y.qq.com/wiki" {
		t.Errorf("URL = %q", w.URL)
	}
	if params["wiki_singer"] != float64(1) {
		t.Errorf("wiki_singer = %v, want 1", params["wiki_singer"])
	}
	if mids, ok := params["singer_mids"].([]any); !ok || len(mids) != 1 || mids[0] != "s1" {
		t.Errorf("singer_mids = %v", params["singer_mids"])
	}
}
