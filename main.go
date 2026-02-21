package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"github.com/zulfikawr/ttui/internal/config"
)

func main() {
	cfg := config.Load()

	// Setting up the client
	client := telegram.NewClient(cfg.AppID, cfg.AppHash, telegram.Options{})

	if err := client.Run(context.Background(), func(ctx context.Context) error {
		// This is where we will eventually initialize the BubbleTea TUI
		fmt.Println("Successfully connected to MTProto!")

		// Check auth status
		status, err := client.Auth().Status(ctx)
		if err != nil {
			return err
		}

		if !status.Authorized {
			fmt.Println("Not authorized. We need to implement the login flow.")
			// We'll add the interactive login here in the next step
		} else {
			fmt.Println("Authorized as a user.")
			
			// Simple test: Fetch user info
			self, err := client.Self(ctx)
			if err != nil {
				return err
			}
			fmt.Printf("Logged in as: %s %s (@%s)\n", self.FirstName, self.LastName, self.Username)
		}

		return nil
	}); err != nil {
		log.Fatal(err)
	}
}
