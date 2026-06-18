package spotify

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func (c *Client) GetPlaybackState() (*PlaybackState, error) {
	var s PlaybackState
	if err := c.get("/me/player", &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func (c *Client) Play(contextURI, trackURI string) error {
	body := map[string]any{}
	if contextURI != "" {
		body["context_uri"] = contextURI
	} else if trackURI != "" {
		body["uris"] = []string{trackURI}
	}
	b, _ := json.Marshal(body)
	return c.put("/me/player/play", bytes.NewReader(b))
}

func (c *Client) Pause() error {
	return c.put("/me/player/pause", nil)
}

func (c *Client) Next() error {
	return c.post("/me/player/next", nil)
}

func (c *Client) Previous() error {
	return c.post("/me/player/previous", nil)
}

func (c *Client) SetVolume(pct int) error {
	return c.put(fmt.Sprintf("/me/player/volume?volume_percent=%d", pct), nil)
}

func (c *Client) Seek(ms int) error {
	return c.put(fmt.Sprintf("/me/player/seek?position_ms=%d", ms), nil)
}

func (c *Client) SetShuffle(on bool) error {
	return c.put(fmt.Sprintf("/me/player/shuffle?state=%v", on), nil)
}

func (c *Client) SetRepeat(mode string) error {
	return c.put(fmt.Sprintf("/me/player/repeat?state=%s", mode), nil)
}
