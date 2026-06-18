package ui

import (
	"fmt"
	"strings"

	"spotui/internal/player"
	"spotui/internal/spotify"

	tea "github.com/charmbracelet/bubbletea"
)

type libraryDataMsg struct {
	playlists []spotify.Playlist
	recent    []spotify.Track
	liked     []spotify.Track
}

type LibraryModel struct {
	client    *spotify.Client
	playlists []spotify.Playlist
	recent    []spotify.Track
	liked     []spotify.Track
	section   int // 0=playlists 1=recent 2=liked
	cursor    int
	loaded    bool
}

func NewLibraryModel(client *spotify.Client) LibraryModel {
	return LibraryModel{client: client}
}

func (m LibraryModel) Init() tea.Cmd {
	return func() tea.Msg {
		pl, _ := m.client.GetPlaylists(50, 0)
		rc, _ := m.client.GetRecentlyPlayed(20)
		lk, _ := m.client.GetLikedSongs(50, 0)
		return libraryDataMsg{playlists: pl, recent: rc, liked: lk}
	}
}

func (m LibraryModel) Update(msg tea.Msg) (LibraryModel, tea.Cmd) {
	switch msg := msg.(type) {
	case libraryDataMsg:
		m.playlists = msg.playlists
		m.recent = msg.recent
		m.liked = msg.liked
		m.loaded = true
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			m.section = (m.section + 1) % 3
			m.cursor = 0
		case "j", "down":
			m.cursor++
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "enter":
			m.playSelected()
		}
	}
	return m, nil
}

func (m *LibraryModel) playSelected() {
	switch m.section {
	case 0:
		if m.cursor < len(m.playlists) {
			m.client.Play(m.playlists[m.cursor].URI, "")
		}
	case 1:
		if m.cursor < len(m.recent) {
			m.client.Play("", m.recent[m.cursor].URI)
		}
	case 2:
		if m.cursor < len(m.liked) {
			m.client.Play("", m.liked[m.cursor].URI)
		}
	}
}

var libSections = []string{"Playlists", "Recently Played", "Liked Songs"}

func (m LibraryModel) View(w, h int, _ *player.State) string {
	if !m.loaded {
		return styleMuted.Render("\n  Loading library...")
	}

	var b strings.Builder
	b.WriteString("\n")
	for i, name := range libSections {
		if i == m.section {
			b.WriteString(styleSelected.Render(" [" + name + "] "))
		} else {
			b.WriteString(styleMuted.Render("  " + name + "  "))
		}
	}
	b.WriteString("\n\n")

	var items []string
	switch m.section {
	case 0:
		for _, p := range m.playlists {
			items = append(items, fmt.Sprintf("%-40s %d tracks", p.Name, p.Tracks.Total))
		}
	case 1:
		for _, t := range m.recent {
			items = append(items, fmt.Sprintf("%-40s %s", t.Name, t.ArtistName()))
		}
	case 2:
		for _, t := range m.liked {
			items = append(items, fmt.Sprintf("%-40s %s", t.Name, t.ArtistName()))
		}
	}

	// Clamp cursor
	if m.cursor >= len(items) && len(items) > 0 {
		m.cursor = len(items) - 1
	}

	maxDisplay := h - 10
	start := 0
	if m.cursor > maxDisplay {
		start = m.cursor - maxDisplay
	}
	for i := start; i < len(items) && i < start+maxDisplay; i++ {
		if i == m.cursor {
			b.WriteString(styleSelected.Render("▶  "+items[i]) + "\n")
		} else {
			b.WriteString("    " + items[i] + "\n")
		}
	}

	b.WriteString("\n" + styleMuted.Render("  [tab] switch section  [j/k] navigate  [enter] play  [1] player"))
	return b.String()
}
