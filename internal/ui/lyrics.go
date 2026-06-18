package ui

import (
	"strings"

	"spotui/internal/lyrics"
	"spotui/internal/player"
	"spotui/internal/spotify"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type lyricsLoadedMsg []lyrics.Line

type LyricsModel struct {
	track *spotify.Track
	lines []lyrics.Line
	w, h  int
}

func NewLyricsModel(track *spotify.Track) LyricsModel {
	m := LyricsModel{track: track}
	// Load lyrics in background
	go func() {}()
	return m
}

func (m LyricsModel) Init() tea.Cmd {
	if m.track == nil {
		return nil
	}
	t := m.track
	return func() tea.Msg {
		lines, _ := lyrics.Fetch(t.ArtistName(), t.Name, t.Duration/1000)
		return lyricsLoadedMsg(lines)
	}
}

func (m LyricsModel) Update(msg tea.Msg) (LyricsModel, tea.Cmd) {
	if msg, ok := msg.(lyricsLoadedMsg); ok {
		m.lines = []lyrics.Line(msg)
	}
	return m, nil
}

func (m *LyricsModel) SetSize(w, h int) {
	m.w, m.h = w, h
}

var styleActiveLyric = lipgloss.NewStyle().
	Foreground(lipgloss.Color("10")).
	Bold(true)

func (m LyricsModel) View(w, h int, s *player.State) string {
	if m.track == nil {
		return styleMuted.Render("\n  No track playing")
	}
	if len(m.lines) == 0 {
		return styleMuted.Render("\n  Loading lyrics for " + m.track.Name + "...")
	}

	active := lyrics.ActiveLine(m.lines, s.Progress())

	// Show a window of lines centered on active
	half := (h - 6) / 2
	start := active - half
	if start < 0 {
		start = 0
	}
	end := start + h - 6
	if end > len(m.lines) {
		end = len(m.lines)
	}

	var b strings.Builder
	b.WriteString("\n")
	for i := start; i < end; i++ {
		line := m.lines[i].Text
		padded := centerPad(line, w)
		if i == active {
			b.WriteString(styleActiveLyric.Render(padded) + "\n")
		} else {
			dist := active - i
			if dist < 0 {
				dist = -dist
			}
			fade := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
			if dist <= 2 {
				fade = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
			}
			b.WriteString(fade.Render(padded) + "\n")
		}
	}

	return b.String()
}

func centerPad(s string, w int) string {
	pad := (w - len(s)) / 2
	if pad < 0 {
		pad = 0
	}
	return strings.Repeat(" ", pad) + s
}
