package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/glebarez/sqlite"
)

type DB struct {
	conn *sql.DB
}

func New(dbPath string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, err
	}

	if _, err := conn.Exec(`
		CREATE TABLE IF NOT EXISTS Xaccounts (
			username TEXT PRIMARY KEY,
			name TEXT,
			tweet_catch INTEGER DEFAULT 0,
			last_post_id TEXT,
			last_post TEXT
		)
	`); err != nil {
		_ = conn.Close()
		return nil, err
	}

	if _, err := conn.Exec(`
		CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL DEFAULT ''
		)
	`); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &DB{conn: conn}, nil
}

func (d *DB) Close() error {
	if d == nil || d.conn == nil {
		return nil
	}
	return d.conn.Close()
}

func (d *DB) AddAccount(username, name string) error {
	_, err := d.conn.Exec(`
		INSERT INTO Xaccounts (username, name, tweet_catch, last_post_id, last_post)
		VALUES (?, ?, 0, NULL, NULL)
	`, username, name)
	return err
}

func (d *DB) DeleteAccount(username string) (bool, error) {
	result, err := d.conn.Exec(`DELETE FROM Xaccounts WHERE username = ?`, username)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	return affected > 0, err
}

func (d *DB) SetSetting(key, value string) error {
	_, err := d.conn.Exec(`
		INSERT INTO settings (key, value)
		VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, key, value)
	return err
}

func (d *DB) GetSetting(key string) (string, error) {
	var value string
	err := d.conn.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

func (d *DB) GetChannelButton() (label, url string) {
	label, _ = d.GetSetting("channel_button_label")
	if label == "" {
		label = "Iran X Daily"
	}
	url, _ = d.GetSetting("channel_button_url")
	if url == "" {
		url = "https://t.me/IranXDaily"
	}
	return label, url
}

func (d *DB) SetChannelButton(label, url string) error {
	if err := d.SetSetting("channel_button_label", strings.TrimSpace(label)); err != nil {
		return err
	}
	return d.SetSetting("channel_button_url", strings.TrimSpace(url))
}

func (d *DB) GetAccounts() ([]Account, error) {
	rows, err := d.conn.Query(`SELECT username, name, tweet_catch, last_post_id, last_post FROM Xaccounts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var a Account
		var name, lastPostID, lastPost sql.NullString
		if err := rows.Scan(&a.Username, &name, &a.TweetCatch, &lastPostID, &lastPost); err != nil {
			return nil, err
		}
		a.Name = name
		a.LastPostID = lastPostID
		a.LastPost = lastPost
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (d *DB) GetAccountByUsername(username string) (*Account, error) {
	row := d.conn.QueryRow(`SELECT username, name, tweet_catch, last_post_id, last_post FROM Xaccounts WHERE username = ?`, username)
	var a Account
	var name, lastPostID, lastPost sql.NullString
	if err := row.Scan(&a.Username, &name, &a.TweetCatch, &lastPostID, &lastPost); err != nil {
		return nil, err
	}
	a.Name = name
	a.LastPostID = lastPostID
	a.LastPost = lastPost
	return &a, nil
}

func (d *DB) UpdateLastPost(username, postID, text string) error {
	result, err := d.conn.Exec(`
		UPDATE Xaccounts
		SET last_post_id = ?, last_post = ?, tweet_catch = tweet_catch + 1
		WHERE username = ?
	`, postID, text, username)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("account not found: %s", username)
	}
	return nil
}
