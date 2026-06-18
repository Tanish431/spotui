package spotify

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"spotui/internal/auth"
)

type Client struct {
	token      *auth.Token
	httpClient *http.Client
}

func NewClient(t *auth.Token) *Client {
	return &Client{token: t, httpClient: &http.Client{}}
}

func (c *Client) get(endpoint string, out any) error {
	if c.token.IsExpired() {
		t, err := auth.RefreshToken(c.token)
		if err != nil {
			return fmt.Errorf("token refresh: %w", err)
		}
		c.token = t
	}
	req, _ := http.NewRequest("GET", "https://api.spotify.com/v1"+endpoint, nil)
	req.Header.Set("Authorization", "Bearer "+c.token.AccessToken)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 204 {
		return nil
	}
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("spotify %d: %s", resp.StatusCode, b)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) put(endpoint string, body io.Reader) error {
	if c.token.IsExpired() {
		t, _ := auth.RefreshToken(c.token)
		c.token = t
	}
	req, _ := http.NewRequest("PUT", "https://api.spotify.com/v1"+endpoint, body)
	req.Header.Set("Authorization", "Bearer "+c.token.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) post(endpoint string, body io.Reader) error {
	if c.token.IsExpired() {
		t, _ := auth.RefreshToken(c.token)
		c.token = t
	}
	req, _ := http.NewRequest("POST", "https://api.spotify.com/v1"+endpoint, body)
	req.Header.Set("Authorization", "Bearer "+c.token.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}
