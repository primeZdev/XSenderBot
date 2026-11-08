package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	BotToken    string
	AdminIDs    []int64
	ChannelID   int64
	TimeToSleep time.Duration
	DBPath      string
}

func Load() Config {
	_ = godotenv.Load(".env")

	token := strings.TrimSpace(os.Getenv("BOT_TOKEN"))
	if token == "" {
		panic("BOT_TOKEN is required")
	}

	adminIDs, err := parseIDs(os.Getenv("ADMINS_IDS"))
	if err != nil {
		panic("ADMINS_IDS must be a comma-separated list of integers")
	}

	channelID, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("CHANNEL_ID")), 10, 64)
	if err != nil || channelID == 0 {
		panic("CHANNEL_ID is required")
	}

	sleepSeconds, err := strconv.Atoi(strings.TrimSpace(os.Getenv("TIME_TO_SLEEP")))
	if err != nil || sleepSeconds <= 0 {
		sleepSeconds = 1800
	}

	dbPath, err := filepath.Abs(filepath.Join("data", "xsenderbot.db"))
	if err != nil {
		dbPath = filepath.Join("data", "xsenderbot.db")
	}

	return Config{
		BotToken:    token,
		AdminIDs:    adminIDs,
		ChannelID:   channelID,
		TimeToSleep: time.Duration(sleepSeconds) * time.Second,
		DBPath:      dbPath,
	}
}

func parseIDs(value string) ([]int64, error) {
	parts := strings.Split(value, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		id, err := strconv.ParseInt(trimmed, 10, 64)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}
