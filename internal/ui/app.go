package ui

import (
	"time"

	"spotui/internal/player"
	"spotui/internal/spotify"

	tea "github.com/charmbracelet/bubbletea"
)

type view int

const (
	viewPlayer view = iota
	viewSearch
	viewLibrary
	viewLyrics
)

type tickMsg time.Time
type playbackMsg *spotify.PlaybackState

type App struct {
	client  *spotify.Client
	state   player.State
	view    view
	width   int
	height  int
	search  SearchModel
	library LibraryModel
	lyrics  LyricsModel
}

func NewApp(client *spotify.Client) *App {
	return &App{
		client:  client,
		search:  NewSearchModel(client),
		library: NewLibraryModel(client),
	}
}

func (a *App) Init() tea.Cmd {
	return tea.Batch(
		tickEvery(500*time.Millisecond),
		fetchPlayback(a.client),
	)
}

func tickEvery(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func fetchPlayback(c *spotify.Client) tea.Cmd {
	return func() tea.Msg {
		pb, _ := c.GetPlaybackState()
		return playbackMsg(pb)
	}
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.lyrics.SetSize(msg.Width, msg.Height)

	case tickMsg:
		cmds := []tea.Cmd{tickEvery(500 * time.Millisecond)}
		// Poll Spotify every 3 seconds
		if time.Since(a.state.LastUpdated) > 3*time.Second {
			cmds = append(cmds, fetchPlayback(a.client))
		}
		return a, tea.Batch(cmds...)

	case playbackMsg:
		prev := a.state.Playback
		a.state.Update((*spotify.PlaybackState)(msg))
		// If track changed, refresh lyrics
		if msg != nil && (prev == nil || prev.Item == nil ||
			(msg.Item != nil && msg.Item.ID != prev.Item.ID)) {
			if msg.Item != nil {
				a.lyrics = NewLyricsModel(msg.Item)
			}
		}
		return a, nil

	case tea.KeyMsg:
		return a.handleKey(msg)
	}

	// Delegate to active sub-model
	var cmd tea.Cmd
	switch a.view {
	case viewSearch:
		a.search, cmd = a.search.Update(msg)
	case viewLibrary:
		a.library, cmd = a.library.Update(msg)
	case viewLyrics:
		a.lyrics, cmd = a.lyrics.Update(msg)
	}
	return a, cmd
}

func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global keys work from any view
	switch msg.String() {
	case "q", "ctrl+c":
		return a, tea.Quit
	case " ":
		return a, a.togglePlay()
	case "n":
		return a, tea.Cmd(func() tea.Msg {
			a.client.Next()
			return fetchPlayback(a.client)()
		})
	case "p":
		return a, tea.Cmd(func() tea.Msg {
			a.client.Previous()
			return fetchPlayback(a.client)()
		})
	case "+", "=":
		if a.state.Playback != nil {
			v := min(100, a.state.Playback.Device.Volume+5)
			a.client.SetVolume(v)
		}
	case "-":
		if a.state.Playback != nil {
			v := max(0, a.state.Playback.Device.Volume-5)
			a.client.SetVolume(v)
		}
	case "s":
		if a.state.Playback != nil {
			a.client.SetShuffle(!a.state.Playback.ShuffleState)
		}
	case "r":
		if a.state.Playback != nil {
			next := map[string]string{
				"off": "context", "context": "track", "track": "off",
			}
			a.client.SetRepeat(next[a.state.Playback.RepeatState])
		}
	case "1":
		a.view = viewPlayer
	case "2":
		a.view = viewSearch
		return a, a.search.Init()
	case "3":
		a.view = viewLibrary
		return a, a.library.Init()
	case "4":
		a.view = viewLyrics
	}

	// Delegate to sub-model
	var cmd tea.Cmd
	switch a.view {
	case viewSearch:
		a.search, cmd = a.search.Update(msg)
	case viewLibrary:
		a.library, cmd = a.library.Update(msg)
	}
	return a, cmd
}

func (a *App) togglePlay() tea.Cmd {
	return func() tea.Msg {
		if a.state.Playback != nil && a.state.Playback.IsPlaying {
			a.client.Pause()
		} else {
			a.client.Play("", "")
		}
		time.Sleep(100 * time.Millisecond)
		return fetchPlayback(a.client)()
	}
}

func (a *App) View() string {
	switch a.view {
	case viewSearch:
		return a.search.View(a.width, a.height, &a.state)
	case viewLibrary:
		return a.library.View(a.width, a.height, &a.state)
	case viewLyrics:
		return a.lyrics.View(a.width, a.height, &a.state)
	default:
		return RenderPlayer(a.width, a.height, &a.state)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
