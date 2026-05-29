package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"primsvc/internal/storage"
	"time"

	_ "modernc.org/sqlite"
)

type Storage struct {
	db *sql.DB
}

func New(storagePath string) (*Storage, error) {
	const fName = "storage.sqlite.New"
	db, err := sql.Open("sqlite", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fName, err)
	}
	stmt, err := db.Prepare(
		"create table if not exists " +
			"url(id integer primary key autoincrement, alias text not null unique, url text not null);" +
			"create index if not exists idx_alias on url (alias);")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fName, err)
	}

	_, err = stmt.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fName, err)
	}
	return &Storage{db: db}, nil
}

func (s *Storage) AddURL(newURL string) (string, error) {
	const fName = "storage.sqlite.SaveURL"
	alias := "alias" + time.Now().Format("20060102150405")
	_, err := s.db.Exec("insert into url(alias, url) values(?, ?)", alias, newURL)
	if err != nil {
		return "", fmt.Errorf("%s: %w", fName, err)
	}
	return alias, nil
}

func (s *Storage) GetURL(alias string) (string, error) {
	const fName = "storage.sqlite.GetURL"
	var resURL string
	err := s.db.QueryRow("select url from url where alias = ?", alias).Scan(&resURL)
	if errors.Is(err, sql.ErrNoRows) {
		return "NA", storage.ErrURLNotFound
	}
	if err != nil {
		return "", fmt.Errorf("%s: %w", fName, err)
	}
	return resURL, nil
}

func (s *Storage) DeleteURL(alias string) error {
	const fName = "storage.sqlite.DeleteURL"
	_, err := s.db.Exec("delete from url where alias = ?", alias)
	if err != nil {
		return storage.ErrURLDelete
	}
	return nil
}
