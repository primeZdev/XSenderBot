package storage

import "database/sql"

// Account represents a tracked X account.
type Account struct {
	Username   string
	Name       sql.NullString
	TweetCatch int
	LastPostID sql.NullString
	LastPost   sql.NullString
}

// Setting stores small admin-config settings like channel button text and URL.
type Setting struct {
	Key   string
	Value string
}
