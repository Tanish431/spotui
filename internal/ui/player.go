package ui

import (
	"fmt"
	"strings"

	"spotui/internal/player"

	"github.com/charmbracelet/lipgloss"
)

var (
	styleBold   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	styleMuted  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleBar    = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	styleStatus = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	styleBorder = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)
)

func RenderPlayer(w, h int, s *player.State) string {
	if s.Playback == nil || s.Playback.Item == nil {
		return centerText(w, h, styleMuted.Render("No active playback\n\nOpen Spotify on any device and start playing"))
	}

	pb := s.Playback
	track := pb.Item

	title := styleBold.Render(track.Name)
	artist := styleMuted.Render(track.ArtistName() + " — " + track.Album.Name)

	progress := s.Progress()
	bar := progressBar(w-4, progress, track.Duration)

	elapsed := fmtDur(progress)
	total := fmtDur(track.Duration)
	timeStr := styleStatus.Render(fmt.Sprintf("  %s / %s", elapsed, total))

	playIcon := "▶"
	if pb.IsPlaying {
		playIcon = "⏸"
	}
	shuffleIcon := "⇄"
	if pb.ShuffleState {
		shuffleIcon = styleBold.Render("⇄")
	}
	repeatIcon := map[string]string{
		"off": "↺", "context": styleBold.Render("↺"), "track": styleBold.Render("↻"),
	}[pb.RepeatState]

	controls := fmt.Sprintf("  %s  ⏮  %s  ⏭  vol:%d%%  %s  %s",
		shuffleIcon, playIcon, pb.Device.Volume, repeatIcon, styleMuted.Render("  device: "+pb.Device.Name))

	keys := styleMuted.Render("  [space] play/pause  [n/p] next/prev  [+/-] vol  [s] shuffle  [r] repeat  [2] search  [3] library  [4] lyrics  [q] quit")

	return strings.Join([]string{
		"",
		"  " + title,
		"  " + artist,
		"",
		"  " + bar,
		timeStr,
		"",
		controls,
		"",
		keys,
	}, "\n")
}

func progressBar(width, progress, total int) string {
	if total == 0 || width <= 0 {
		return ""
	}
	filled := width * progress / total
	if filled > width {
		filled = width
	}
	bar := strings.Repeat("─", filled) + "●" + strings.Repeat("─", width-filled)
	return styleBar.Render(bar)
}

func fmtDur(ms int) string {
	s := ms / 1000
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func centerText(w, h int, text string) string {
	lines := strings.Split(text, "\n")
	topPad := (h - len(lines)) / 2
	var b strings.Builder
	for i := 0; i < topPad; i++ {
		b.WriteString("\n")
	}
	for _, l := range lines {
		pad := (w - len(l)) / 2
		if pad < 0 {
			pad = 0
		}
		b.WriteString(strings.Repeat(" ", pad) + l + "\n")
	}
	return b.String()
}
