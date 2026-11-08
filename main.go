package main

import (
	"log"
	"time"

	"xsenderbot/internal/config"
	"xsenderbot/internal/nitter"
	"xsenderbot/internal/storage"
	"xsenderbot/internal/telegram"
)

func main() {
	cfg := config.Load()

	db, err := storage.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer db.Close()

	bot, err := telegram.New(cfg, db)
	if err != nil {
		log.Fatalf("failed to initialize telegram bot: %v", err)
	}

	go func() {
		for {
			accounts, err := db.GetAccounts()
			if err != nil {
				log.Printf("failed to list accounts: %v", err)
				time.Sleep(cfg.TimeToSleep)
				continue
			}

			for _, account := range accounts {
				post, err := nitter.FetchLatestPost(account.Username)
				if err != nil {
					log.Printf("fetch error for %s: %v", account.Username, err)
					continue
				}
				if post == nil {
					continue
				}

				lastPostID := account.LastPostID.String
				lastPostText := account.LastPost.String
				if post.ID == lastPostID || post.Text == lastPostText {
					continue
				}

				name := account.Name.String
				if name == "" {
					name = account.Username
				}
				if err := bot.SendPostToChannel(name, post); err != nil {
					log.Printf("failed to send post for %s: %v", account.Username, err)
					continue
				}

				if err := db.UpdateLastPost(account.Username, post.ID, post.Text); err != nil {
					log.Printf("failed to update last post for %s: %v", account.Username, err)
				}
			}

			time.Sleep(cfg.TimeToSleep)
		}
	}()

	bot.Run()
}
