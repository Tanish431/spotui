package main

import (
	"fmt"
	"os"

	"spotui/internal/auth"
	"spotui/internal/spotify"
	"spotui/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	token, err := auth.LoadToken()
	if err != nil || token.IsExpired() {
		token, err = auth.RunOAuthFlow()
		if err != nil {
			fmt.Fprintf(os.Stderr, "auth failed: %v\n", err)
			os.Exit(1)
		}
	}

	client := spotify.NewClient(token)
	app := ui.NewApp(client)

	p := tea.NewProgram(app, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
