package ui

import (
	"fmt"
	"strings"

	"spotui/internal/player"
	"spotui/internal/spotify"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type searchResultsMsg *spotify.SearchResults

type SearchModel struct {
	client  *spotify.Client
	input   textinput.Model
	results *spotify.SearchResults
	cursor  int
	section int // 0=tracks 1=artists 2=albums 3=playlists
	loading bool
}

func NewSearchModel(client *spotify.Client) SearchModel {
	ti := textinput.New()
	ti.Placeholder = "Search songs, artists, albums..."
	ti.Focus()
	return SearchModel{client: client, input: ti}
}

func (m SearchModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m SearchModel) Update(msg tea.Msg) (SearchModel, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case searchResultsMsg:
		m.results = (*spotify.SearchResults)(msg)
		m.loading = false
		m.cursor = 0
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if m.input.Focused() {
				m.loading = true
				q := m.input.Value()
				return m, func() tea.Msg {
					r, _ := m.client.Search(q, "track,artist,album,playlist", 10)
					return searchResultsMsg(r)
				}
			}
			m.playSelected()
		case "tab":
			m.section = (m.section + 1) % 4
			m.cursor = 0
		case "shift+tab":
			m.section = (m.section + 3) % 4
			m.cursor = 0
		case "j", "down":
			m.cursor++
		case "k", "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "esc":
			m.input.Focus()
		}
	}
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *SearchModel) playSelected() {
	if m.results == nil {
		return
	}
	switch m.section {
	case 0:
		if m.cursor < len(m.results.Tracks.Items) {
			t := m.results.Tracks.Items[m.cursor]
			m.client.Play("", t.URI)
		}
	case 1:
		if m.cursor < len(m.results.Artists.Items) {
			// play artist top tracks
		}
	case 2:
		if m.cursor < len(m.results.Albums.Items) {
			a := m.results.Albums.Items[m.cursor]
			m.client.Play(a.URI, "")
		}
	case 3:
		if m.cursor < len(m.results.Playlists.Items) {
			p := m.results.Playlists.Items[m.cursor]
			m.client.Play(p.URI, "")
		}
	}
}

var styleSelected = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
var sectionNames = []string{"Tracks", "Artists", "Albums", "Playlists"}

func (m SearchModel) View(w, h int, _ *player.State) string {
	var b strings.Builder
	b.WriteString("\n  " + m.input.View() + "\n\n")

	if m.loading {
		b.WriteString(styleMuted.Render("  Searching...\n"))
		return b.String()
	}
	if m.results == nil {
		b.WriteString(styleMuted.Render("  Type and press Enter to search\n"))
		return b.String()
	}

	// Tab headers
	for i, name := range sectionNames {
		if i == m.section {
			b.WriteString(styleSelected.Render(" [" + name + "] "))
		} else {
			b.WriteString(styleMuted.Render("  " + name + "  "))
		}
	}
	b.WriteString("\n\n")

	// Section content
	switch m.section {
	case 0:
		for i, t := range m.results.Tracks.Items {
			line := fmt.Sprintf("  %-40s %s", t.Name, t.ArtistName())
			if i == m.cursor {
				b.WriteString(styleSelected.Render("▶ "+line) + "\n")
			} else {
				b.WriteString("  " + line + "\n")
			}
		}
	case 1:
		for i, a := range m.results.Artists.Items {
			if i == m.cursor {
				b.WriteString(styleSelected.Render("▶  "+a.Name) + "\n")
			} else {
				b.WriteString("    " + a.Name + "\n")
			}
		}
	case 2:
		for i, a := range m.results.Albums.Items {
			line := fmt.Sprintf("%-40s %s", a.Name, a.Artists[0].Name)
			if i == m.cursor {
				b.WriteString(styleSelected.Render("▶  "+line) + "\n")
			} else {
				b.WriteString("    " + line + "\n")
			}
		}
	case 3:
		for i, p := range m.results.Playlists.Items {
			line := fmt.Sprintf("%-40s %d tracks", p.Name, p.Tracks.Total)
			if i == m.cursor {
				b.WriteString(styleSelected.Render("▶  "+line) + "\n")
			} else {
				b.WriteString("    " + line + "\n")
			}
		}
	}

	b.WriteString("\n" + styleMuted.Render("  [tab] switch section  [j/k] navigate  [enter] play  [1] player"))
	return b.String()
}
