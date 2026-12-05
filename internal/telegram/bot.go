package telegram

import (
	"fmt"
	"log"
	"strings"

	"xsenderbot/internal/config"
	"xsenderbot/internal/nitter"
	"xsenderbot/internal/storage"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type userFlow struct {
	mode     string
	username string
	label    string
	url      string
}

type Bot struct {
	client *tgbotapi.BotAPI
	cfg    config.Config
	db     *storage.DB
	flows  map[int64]userFlow
	seen   map[int]struct{}
}

func New(cfg config.Config, db *storage.DB) (*Bot, error) {
	bot, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		return nil, err
	}
	bot.Debug = false
	return &Bot{client: bot, cfg: cfg, db: db, flows: make(map[int64]userFlow), seen: make(map[int]struct{})}, nil
}

func (b *Bot) Run() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := b.client.GetUpdatesChan(u)

	for update := range updates {
		if update.UpdateID != 0 {
			if _, exists := b.seen[update.UpdateID]; exists {
				continue
			}
			b.seen[update.UpdateID] = struct{}{}
		}

		if update.CallbackQuery != nil {
			if err := b.handleCallback(update.CallbackQuery); err != nil {
				log.Printf("callback failed: %v", err)
			}
			continue
		}
		if update.Message == nil {
			continue
		}
		if update.Message.IsCommand() {
			if err := b.handleCommand(update.Message); err != nil {
				log.Printf("command failed: %v", err)
			}
			continue
		}
		if err := b.handleText(update.Message); err != nil {
			log.Printf("text handling failed: %v", err)
		}
	}
}

func (b *Bot) handleCommand(msg *tgbotapi.Message) error {
	if msg == nil || msg.From == nil {
		return nil
	}
	if !isAdmin(msg.From.ID, b.cfg.AdminIDs) {
		return nil
	}

	switch msg.Command() {
	case "start":
		return b.sendAdminMenu(msg.Chat.ID)
	case "add_account":
		return b.startAddAccount(msg.Chat.ID, msg.From.ID)
	case "view_accounts":
		return b.viewAccounts(msg.Chat.ID)
	case "set_channel_button":
		return b.startSetChannelButton(msg.Chat.ID, msg.From.ID)
	default:
		return nil
	}
}

func (b *Bot) handleCallback(cb *tgbotapi.CallbackQuery) error {
	if cb == nil || cb.From == nil {
		return nil
	}
	if !isAdmin(cb.From.ID, b.cfg.AdminIDs) {
		return nil
	}

	switch cb.Data {
	case "menu:add_account":
		return b.startAddAccount(cb.Message.Chat.ID, cb.From.ID)
	case "menu:view_accounts":
		return b.viewAccounts(cb.Message.Chat.ID)
	case "menu:delete_account":
		return b.startDeleteAccount(cb.Message.Chat.ID, cb.From.ID)
	case "menu:set_channel_button":
		return b.startSetChannelButton(cb.Message.Chat.ID, cb.From.ID)
	case "menu:cancel":
		delete(b.flows, cb.From.ID)
		callback := tgbotapi.NewCallback(cb.ID, "Operation cancelled.")
		if _, err := b.client.Request(callback); err != nil {
			return err
		}
		return b.sendAdminMenu(cb.Message.Chat.ID)
	default:
		callback := tgbotapi.NewCallback(cb.ID, "Unknown action.")
		_, err := b.client.Request(callback)
		return err
	}
}

func (b *Bot) handleText(msg *tgbotapi.Message) error {
	if msg == nil || msg.From == nil {
		return nil
	}
	if !isAdmin(msg.From.ID, b.cfg.AdminIDs) {
		return nil
	}

	flow, ok := b.flows[msg.From.ID]
	if !ok {
		return nil
	}

	switch flow.mode {
	case "add_username":
		username := normalizeUsername(msg.Text)
		if username == "" {
			_, err := b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, "❌ Username is empty. Please send a valid X username like @elonmusk or elonmusk."))
			return err
		}
		flow.username = username
		flow.mode = "add_name"
		b.flows[msg.From.ID] = flow
		nameMsg := tgbotapi.NewMessage(msg.Chat.ID, "2. Enter the display name for this account (optional):")
		nameMsg.ReplyMarkup = cancelKeyboard()
		_, err := b.client.Send(nameMsg)
		return err
	case "add_name":
		name := strings.TrimSpace(msg.Text)
		if name == "" {
			name = flow.username
		}
		if err := b.db.AddAccount(flow.username, name); err != nil {
			_, sendErr := b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("❌ Failed to add account '%s': %v", flow.username, err)))
			if sendErr != nil {
				return sendErr
			}
			return err
		}
		delete(b.flows, msg.From.ID)
		_, err := b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("✅ Account '%s' has been added.", flow.username)))
		if err != nil {
			return err
		}
		return b.sendAdminMenu(msg.Chat.ID)
	case "delete_username":
		username := normalizeUsername(msg.Text)
		deleted, err := b.db.DeleteAccount(username)
		delete(b.flows, msg.From.ID)
		if err != nil {
			_, sendErr := b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("❌ Failed to delete account '%s': %v", username, err)))
			if sendErr != nil {
				return sendErr
			}
			return err
		}
		if !deleted {
			_, err = b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("❌ Account '%s' not found.", username)))
			if err != nil {
				return err
			}
			return b.sendAdminMenu(msg.Chat.ID)
		}
		_, err = b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("✅ Account '%s' deleted.", username)))
		if err != nil {
			return err
		}
		return b.sendAdminMenu(msg.Chat.ID)
	case "set_button_label":
		label := strings.TrimSpace(msg.Text)
		if label == "" {
			_, err := b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, "❌ Button label cannot be empty."))
			return err
		}
		flow.label = label
		flow.mode = "set_button_url"
		b.flows[msg.From.ID] = flow
		_, err := b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, "2. Enter the target channel URL or username link, for example: https://t.me/my_channel or @my_channel"))
		return err
	case "set_button_url":
		url := strings.TrimSpace(msg.Text)
		if url == "" {
			_, err := b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, "❌ URL cannot be empty."))
			return err
		}
		if err := b.db.SetChannelButton(flow.label, normalizeChannelURL(url)); err != nil {
			_, sendErr := b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("❌ Failed to save channel button: %v", err)))
			if sendErr != nil {
				return sendErr
			}
			return err
		}
		delete(b.flows, msg.From.ID)
		_, err := b.client.Send(tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("✅ Channel button saved: %s -> %s", flow.label, normalizeChannelURL(url))))
		if err != nil {
			return err
		}
		return b.sendAdminMenu(msg.Chat.ID)
	default:
		delete(b.flows, msg.From.ID)
		return nil
	}
}

func (b *Bot) sendAdminMenu(chatID int64) error {
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("➕ Add Account", "menu:add_account"),
			tgbotapi.NewInlineKeyboardButtonData("👀 View Accounts", "menu:view_accounts"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("❌ Delete Account", "menu:delete_account"),
			tgbotapi.NewInlineKeyboardButtonData("🔗 Channel Button", "menu:set_channel_button"),
		),
	)

	msg := tgbotapi.NewMessage(chatID, "<b>Admin Panel</b>\nChoose an action:")
	msg.ReplyMarkup = keyboard
	msg.ParseMode = "HTML"
	_, err := b.client.Send(msg)
	return err
}

func (b *Bot) startAddAccount(chatID int64, userID int64) error {
	b.flows[userID] = userFlow{mode: "add_username"}
	msg := tgbotapi.NewMessage(chatID, "1. Enter the X/Twitter username to add:\nExample: @elonmusk or elonmusk")
	msg.ReplyMarkup = cancelKeyboard()
	_, err := b.client.Send(msg)
	return err
}

func (b *Bot) startDeleteAccount(chatID int64, userID int64) error {
	b.flows[userID] = userFlow{mode: "delete_username"}
	msg := tgbotapi.NewMessage(chatID, "Enter the X/Twitter username to delete:\nExample: @elonmusk or elonmusk")
	msg.ReplyMarkup = cancelKeyboard()
	_, err := b.client.Send(msg)
	return err
}

func cancelKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🚫 Cancel", "menu:cancel"),
		),
	)
}

func (b *Bot) startSetChannelButton(chatID int64, userID int64) error {
	b.flows[userID] = userFlow{mode: "set_button_label"}
	msg := tgbotapi.NewMessage(chatID, "1. Enter the button label for the second channel button, for example: My Channel")
	_, err := b.client.Send(msg)
	return err
}

func (b *Bot) viewAccounts(chatID int64) error {
	accounts, err := b.db.GetAccounts()
	if err != nil {
		return err
	}
	if len(accounts) == 0 {
		_, err = b.client.Send(tgbotapi.NewMessage(chatID, "📭 No accounts found yet."))
		return err
	}

	var lines []string
	for _, account := range accounts {
		name := account.Name.String
		if name == "" {
			name = account.Username
		}
		lines = append(lines, fmt.Sprintf("- %s (%s)", account.Username, name))
	}

	msg := tgbotapi.NewMessage(chatID, "<b>Tracked Accounts</b>\n"+strings.Join(lines, "\n"))
	msg.ParseMode = "HTML"
	_, err = b.client.Send(msg)
	if err != nil {
		return err
	}
	return b.sendAdminMenu(chatID)
}

func (b *Bot) SendPostToChannel(name string, post *nitter.Post) error {
	buttonLabel, buttonURL := b.db.GetChannelButton()
	text := fmt.Sprintf("<b>◟𝕏◝ | New post from: #%s</b>\n\n%s\n\n", name, truncate(post.Text, 4000))
	link := fmt.Sprintf("https://x.com/%s/status/%s", post.Author, post.ID)
	inlineKeyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonURL("View on 𝕏", link),
			tgbotapi.NewInlineKeyboardButtonURL(buttonLabel, buttonURL),
		),
	)

	if len(post.Images) > 0 {
		if len(post.Images) == 1 {
			photoCfg := tgbotapi.NewPhoto(b.cfg.ChannelID, tgbotapi.FileURL(post.Images[0]))
			photoCfg.Caption = text
			photoCfg.ReplyMarkup = inlineKeyboard
			photoCfg.ParseMode = "HTML"
			_, err := b.client.Send(photoCfg)
			if err != nil {
				return err
			}
			return nil
		}

		mediaGroup := make([]interface{}, 0, len(post.Images))
		for i, img := range post.Images {
			input := tgbotapi.NewInputMediaPhoto(tgbotapi.FileURL(img))
			if i == 0 {
				input.Caption = text
				input.ParseMode = "HTML"
			}
			mediaGroup = append(mediaGroup, input)
		}
		_, err := b.client.SendMediaGroup(tgbotapi.NewMediaGroup(b.cfg.ChannelID, mediaGroup))
		if err != nil {
			return err
		}
		return nil
	}

	msg := tgbotapi.NewMessage(b.cfg.ChannelID, text)
	msg.ReplyMarkup = inlineKeyboard
	msg.ParseMode = "HTML"
	_, err := b.client.Send(msg)
	if err != nil {
		return err
	}
	return nil
}

func normalizeUsername(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "@")
	return strings.TrimSpace(value)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func isAdmin(id int64, adminIDs []int64) bool {
	for _, adminID := range adminIDs {
		if id == adminID {
			return true
		}
	}
	return false
}

func normalizeChannelURL(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return value
	}
	if strings.HasPrefix(value, "@") {
		return "https://t.me/" + strings.TrimPrefix(value, "@")
	}
	if strings.HasPrefix(value, "https://") || strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "t.me/") {
		return value
	}
	if strings.HasPrefix(value, "t.me/") || strings.HasPrefix(value, "telegram.me/") {
		return "https://" + value
	}
	return value
}
