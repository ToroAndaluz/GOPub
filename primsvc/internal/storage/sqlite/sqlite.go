package sqlite

import (
	"errors"
	"fmt"
	"time"

	"database/sql"

	_ "modernc.org/sqlite"

	"primsvc/internal/storage"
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
			"url(id integer primary key autoincrement, alias text not null unique, url text not null, " +
			"visits integer not null default 0);" +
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
	row := s.db.QueryRow("select alias from url where url=?", newURL)
	var alias string
	err := row.Scan(&alias)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "Ошибка при поиске записи", err
	}
	if alias != "" {
		return alias, nil
	}
	alias = "alias" + time.Now().Format("20060102150405")
	_, err = s.db.Exec("insert into url(alias, url) values(?, ?)", alias, newURL)
	if err != nil {
		return "", fmt.Errorf("%s: %w", fName, err)
	}
	return alias, nil
}

func (s *Storage) GetURL(alias string) (string, int, error) {
	const fName = "storage.sqlite.GetURL"
	var resURL string
	var visits int

	_, err := s.db.Exec("update url set visits = visits + 1 where alias = ?", alias)
	if err != nil {
		return "", 0, err
	}

	// TODO Взять из кеша

	err = s.db.QueryRow("select url, visits from url where alias = ?", alias).Scan(&resURL, &visits)
	if errors.Is(err, sql.ErrNoRows) {
		return "NA", 0, nil
	}
	if err != nil {
		return "", 0, fmt.Errorf("%s: %w", fName, err)
	}

	// TODO Записать в БД и обновить кеш

	return resURL, visits, nil
}

func (s *Storage) DeleteURL(alias string) error {
	const fName = "storage.sqlite.DeleteURL"
	_, err := s.db.Exec("delete from url where alias = ?", alias)
	if err != nil {
		return storage.ErrURLDelete
	}
	return nil
}
