package netease

import (
	"encoding/json"
	"fmt"
	"net/url"
)

// ReportPlay tells NetEase the listener played a song, for their play
// history, as the web player does. seconds is how long the song runs.
func ReportPlay(id int64, seconds int) error {
	if seconds <= 0 {
		seconds = 240
	}
	logs, err := json.Marshal([]map[string]any{{
		"action": "play",
		"json": map[string]any{
			"download": 0, "end": "playend", "id": id, "sourceId": id,
			"time": seconds, "type": "song", "wifi": 0, "source": "list",
		},
	}})
	if err != nil {
		return err
	}
	var res apiError
	form := url.Values{
		"logs":    {string(logs)},
		"level":   {"info"},
		"logtype": {"user"},
	}
	if err := post("/api/feedback/weblog", form, &res); err != nil {
		return err
	}
	if res.Code != 200 {
		return fmt.Errorf("netease: report play: code %d", res.Code)
	}
	return nil
}
