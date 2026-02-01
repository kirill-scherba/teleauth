package teleauth

import (
	"database/sql"
	"fmt"

	"github.com/kirill-scherba/sqlh"
	"github.com/kirill-scherba/sqlh/query"

	_ "github.com/mattn/go-sqlite3"
)

// DB represents the application's database.
type DB struct {
	*sql.DB
}

// Users represents the users table.
type Users struct {
	Username string `db:"username" db_key:"not null primary key"`
	ChatID   int    `db:"chatid" db_key:"not null unique"`
}

// connDB opens a connection to the SQLite database and ensures the users table
// exists.
func connDB(dataSourceName string) (*DB, error) {

	// Open database
	db, err := sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("could not open database: %w", err)
	}
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("could not connect to database: %w", err)
	}

	// Create create table statement
	createTableStm, err := query.Table[Users]()
	_, err = db.Exec(createTableStm)
	if err != nil {
		return nil, fmt.Errorf("could not create table: %w", err)
	}

	return &DB{db}, nil
}

// GetChatID retrieves a chatid for a given username.
func (db *DB) GetChatID(username string) (chatID int, err error) {
	// Get user by username
	users, err := sqlh.Get[Users](db, sqlh.Where{Field: "username=", Value: username})
	if err != nil {
		return
	}

	// Return chat_id
	chatID = users.ChatID
	return
}

// StoreUser saves or updates a user's chat_id.
func (db *DB) StoreUser(username string, chatID int) error {
	err := sqlh.Insert(db.DB, Users{Username: username, ChatID: chatID})
	return err
}
