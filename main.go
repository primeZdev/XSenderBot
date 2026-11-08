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
			} else {
				log.Printf("[poll] checking %d accounts", len(accounts))
				for _, account := range accounts {
					log.Printf("[poll] account=%s lastID=%q lastText=%q", account.Username, account.LastPostID.String, account.LastPost.String)
					post, err := nitter.FetchLatestPost(account.Username)
					if err != nil {
						log.Printf("[poll] fetch error for %s: %v", account.Username, err)
						continue
					}
					if post == nil {
						log.Printf("[poll] no post returned for %s", account.Username)
						continue
					}

					lastPostID := account.LastPostID.String
					lastPostText := account.LastPost.String
					if post.ID == lastPostID || post.Text == lastPostText {
						log.Printf("[poll] skipping %s because post is same: id=%s text=%q", account.Username, post.ID, post.Text)
						continue
					}

					name := account.Name.String
					if name == "" {
						name = account.Username
					}
					log.Printf("[poll] sending new post for %s => id=%s", account.Username, post.ID)
					if err := bot.SendPostToChannel(name, post); err != nil {
						log.Printf("failed to send post for %s: %v", account.Username, err)
						continue
					}
					log.Printf("[poll] post sent successfully for %s, now updating DB", account.Username)

					if err := db.UpdateLastPost(account.Username, post.ID, post.Text); err != nil {
						log.Printf("failed to update last post for %s: %v", account.Username, err)
					}
				}
			}

			time.Sleep(cfg.TimeToSleep)
		}
	}()

	bot.Run()
}
