package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbletea"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/zulfikawr/ttui/internal/config"
	internal_tg "github.com/zulfikawr/ttui/internal/telegram"
	"github.com/zulfikawr/ttui/internal/tui"
)

func main() {
	cfg := config.Load()

	// 1. Setup Session Storage
	home, _ := os.UserHomeDir()
	sessionDir := filepath.Join(home, ".config", "ttui")
	_ = os.MkdirAll(sessionDir, 0700)
	sessionFile := filepath.Join(sessionDir, "session.json")

	// 2. Setting up the client
	client := telegram.NewClient(cfg.AppID, cfg.AppHash, telegram.Options{
		SessionStorage: &telegram.FileSessionStorage{
			Path: sessionFile,
		},
	})

	// 3. Define the interactive authenticator
	flow := auth.NewFlow(
		internal_tg.TerminalAuth{},
		auth.SendCodeOptions{},
	)

	// 4. Run the client
	if err := client.Run(context.Background(), func(ctx context.Context) error {
		// Authenticate using the flow
		if err := client.Auth().IfNecessary(ctx, flow); err != nil {
			return err
		}

		// Wrap raw client in our internal client
		tgClient := internal_tg.NewClient(client.API())

		// 5. Initialize and Run Bubble Tea
		m := tui.NewModel(ctx, tgClient)
		p := tea.NewProgram(m, tea.WithAltScreen())

		if _, err := p.Run(); err != nil {
			return err
		}

		return nil
	}); err != nil {
		log.Fatal(err)
	}
}
