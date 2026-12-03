package netease

import (
	"net/url"
	"strconv"
	"strings"
)

// SongLikedCount returns how many listeners like a song, written as its
// lists show it, as 12万 or 1.2亿. It is empty for a song none like.
func SongLikedCount(id int64) (string, error) {
	var res struct {
		Data struct {
			Count int64 `json:"count"`
		} `json:"data"`
	}
	q := url.Values{"songId": {strconv.FormatInt(id, 10)}}
	if err := get("/api/song/red/count", q, &res); err != nil {
		return "", err
	}
	if res.Data.Count <= 0 {
		return "", nil
	}
	return compactCount(res.Data.Count), nil
}

// compactCount writes a count as NetEase's lists do, as 12万 or 1.2亿.
func compactCount(n int64) string {
	var value float64
	var unit string
	switch {
	case n >= 100000000:
		value, unit = float64(n)/1e8, "亿"
	case n >= 10000:
		value, unit = float64(n)/1e4, "万"
	default:
		return strconv.FormatInt(n, 10)
	}
	text := strconv.FormatFloat(value, 'f', 1, 64)
	return strings.TrimSuffix(text, ".0") + unit
}
