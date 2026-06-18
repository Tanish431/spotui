package spotify

import "fmt"

type SavedTrack struct {
	Track Track `json:"track"`
}

func (c *Client) GetPlaylists(limit, offset int) ([]Playlist, error) {
	var result struct {
		Items []Playlist `json:"items"`
	}
	err := c.get(fmt.Sprintf("/me/playlists?limit=%d&offset=%d", limit, offset), &result)
	return result.Items, err
}

func (c *Client) GetPlaylistTracks(playlistID string, limit, offset int) ([]Track, error) {
	var result struct {
		Items []struct {
			Track Track `json:"track"`
		} `json:"items"`
	}
	err := c.get(fmt.Sprintf("/playlists/%s/tracks?limit=%d&offset=%d", playlistID, limit, offset), &result)
	if err != nil {
		return nil, err
	}
	tracks := make([]Track, len(result.Items))
	for i, it := range result.Items {
		tracks[i] = it.Track
	}
	return tracks, nil
}
func (c *Client) GetLikedSongs(limit, offset int) ([]Track, error) {
	var result struct {
		Items []SavedTrack `json:"items"`
	}
	err := c.get(fmt.Sprintf("/me/tracks?limit=%d&offset=%d", limit, offset), &result)
	if err != nil {
		return nil, err
	}
	tracks := make([]Track, len(result.Items))
	for i, it := range result.Items {
		tracks[i] = it.Track
	}
	return tracks, nil
}

func (c *Client) GetRecentlyPlayed(limit int) ([]Track, error) {
	var result struct {
		Items []struct {
			Track Track `json:"track"`
		} `json:"items"`
	}
	err := c.get(fmt.Sprintf("/me/player/recently-played?limit=%d", limit), &result)
	if err != nil {
		return nil, err
	}
	tracks := make([]Track, len(result.Items))
	for i, it := range result.Items {
		tracks[i] = it.Track
	}
	return tracks, nil
}

func (c *Client) GetAlbumTracks(albumID string) ([]Track, error) {
	var result struct {
		Items []Track `json:"items"`
	}
	err := c.get(fmt.Sprintf("/albums/%s/tracks?limit=50", albumID), &result)
	return result.Items, err
}

func (c *Client) GetArtistTopTracks(artistID string) ([]Track, error) {
	var result struct {
		Tracks []Track `json:"tracks"`
	}
	err := c.get(fmt.Sprintf("/artists/%s/top-tracks?market=from_token", artistID), &result)
	return result.Tracks, err
}
