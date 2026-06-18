package lyrics

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type Line struct {
	TimeMs int
	Text   string
}

func Fetch(artist, title string, durationSec int) ([]Line, error) {
	u := fmt.Sprintf("https://lrclib.net/api/get?artist_name=%s&track_name=%s&duration=%d",
		url.QueryEscape(artist), url.QueryEscape(title), durationSec)
	resp, err := http.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		SyncedLyrics string `json:"syncedLyrics"`
		PlainLyrics  string `json:"plainLyrics"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result.SyncedLyrics != "" {
		return parseLRC(result.SyncedLyrics), nil
	}
	lines := strings.Split(result.PlainLyrics, "\n")
	out := make([]Line, len(lines))
	for i, l := range lines {
		out[i] = Line{TimeMs: -1, Text: l}
	}
	return out, nil
}

func parseLRC(raw string) []Line {
	var lines []Line
	for _, l := range strings.Split(raw, "\n") {
		l = strings.TrimSpace(l)
		if len(l) < 10 || l[0] != '[' {
			continue
		}
		end := strings.Index(l, "]")
		if end < 0 {
			continue
		}
		ts := l[1:end]
		text := strings.TrimSpace(l[end+1:])
		var mm, ss, cs int
		fmt.Sscanf(ts, "%d:%d.%d", &mm, &ss, &cs)
		d, _ := time.ParseDuration(fmt.Sprintf("%dm%ds", mm, ss))
		ms := int(d.Milliseconds()) + cs*10
		lines = append(lines, Line{TimeMs: ms, Text: text})
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i].TimeMs < lines[j].TimeMs })
	return lines
}

func ActiveLine(lines []Line, progressMs int) int {
	active := 0
	for i, l := range lines {
		if l.TimeMs > 0 && l.TimeMs <= progressMs {
			active = i
		}
	}
	return active
}
