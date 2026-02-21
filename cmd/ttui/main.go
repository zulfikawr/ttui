package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/zulfikawr/ttui/internal/config"
	internal_tg "github.com/zulfikawr/ttui/internal/telegram"
)

func main() {
	cfg := config.Load()

	// 1. Setup Session Storage
	home, _ := os.UserHomeDir()
	sessionDir := filepath.Join(home, ".config", "ttui")
	_ = os.MkdirAll(sessionDir, 0700)
	sessionFile := filepath.Join(sessionDir, "session.json")

	// 2. Setting up the client with Session Storage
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

		fmt.Println("\n✅ Successfully connected and authenticated!")

		self, err := client.Self(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("Logged in as: %s %s (@%s)\n", self.FirstName, self.LastName, self.Username)

		// This is where Phase 3 (Bubble Tea TUI) will eventually take over
		fmt.Println("\nPress Ctrl+C to exit (TUI implementation coming next).")
		<-ctx.Done()
		return nil
	}); err != nil {
		log.Fatal(err)
	}
}
