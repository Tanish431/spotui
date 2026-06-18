package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/pkg/browser"
)

const (
	clientID    = "cb79d293e8104790ae77d7d2af7cc1e9" // paste from Spotify Dashboard
	redirectURI = "http://127.0.0.1:8888/callback"
	scopes      = "user-read-playback-state user-modify-playback-state user-read-currently-playing playlist-read-private playlist-read-collaborative user-library-read user-read-recently-played"
)

type Token struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func (t *Token) IsExpired() bool {
	return time.Now().After(t.ExpiresAt.Add(-30 * time.Second))
}

func RunOAuthFlow() (*Token, error) {
	verifier, challenge, err := pkce()
	if err != nil {
		return nil, err
	}

	state := randomString(16)
	authURL := "https://accounts.spotify.com/authorize?" + url.Values{
		"client_id":             {clientID},
		"response_type":         {"code"},
		"redirect_uri":          {redirectURI},
		"scope":                 {scopes},
		"state":                 {state},
		"code_challenge_method": {"S256"},
		"code_challenge":        {challenge},
	}.Encode()

	codeCh := make(chan string, 1)
	srv := &http.Server{Addr: ":8888"}
	http.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "state mismatch", 400)
			return
		}
		fmt.Fprintln(w, "<html><body><h2>Auth complete! Return to the terminal.</h2></body></html>")
		codeCh <- r.URL.Query().Get("code")
		go srv.Shutdown(context.Background())
	})

	go srv.ListenAndServe()
	browser.OpenURL(authURL)
	fmt.Println("Browser opened - Waiting for Spotify auth")

	code := <-codeCh
	return exchangeCode(code, verifier)
}

func exchangeCode(code, verifier string) (*Token, error) {
	resp, err := http.PostForm("https://accounts.spotify.com/api/token", url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"client_id":     {clientID},
		"code_verifier": {verifier},
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return parseTokenResponse(resp)
}

func RefreshToken(t *Token) (*Token, error) {
	resp, err := http.PostForm("https://accounts.spotify.com/api/token", url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {t.RefreshToken},
		"client_id":     {clientID},
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	newTok, err := parseTokenResponse(resp)
	if err != nil {
		return nil, err
	}
	if newTok.RefreshToken == "" {
		newTok.RefreshToken = t.RefreshToken
	}
	SaveToken(newTok)
	return newTok, nil
}

func parseTokenResponse(resp *http.Response) (*Token, error) {
	var raw struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	return &Token{
		AccessToken:  raw.AccessToken,
		RefreshToken: raw.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(raw.ExpiresIn) * time.Second),
	}, nil
}

func pkce() (verifier, challenge string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return
	}
	verifier = base64.RawURLEncoding.EncodeToString(b)
	h := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(h[:])
	return
}

func randomString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)[:n]
}

func tokenPath() string {
	dir, _ := os.UserConfigDir()
	return dir + "/spotui/token.json"
}

func SaveToken(t *Token) error {
	os.MkdirAll(tokenPath()[:strings.LastIndex(tokenPath(), "/")], 0700)
	f, err := os.Create(tokenPath())
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(t)
}

func LoadToken() (*Token, error) {
	f, err := os.Open(tokenPath())
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var t Token
	return &t, json.NewDecoder(f).Decode(&t)
}
