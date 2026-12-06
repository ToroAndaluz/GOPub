package sqlite

import (
	"errors"
	"fmt"
	"time"

	"database/sql"
	"encoding/json"

	_ "modernc.org/sqlite"

	"primsvc/internal/models/dto/responses"
	"primsvc/internal/repositories/db"
	"primsvc/internal/sentinel_errors"
	"primsvc/log"
)

type Repository struct {
	database *sql.DB
}

func NewRepository(storagePath string) (db.Repository, error) {
	const fName = "repositories.sqlite.New"
	database, err := sql.Open("sqlite", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fName, err)
	}
	stmt, err := database.Prepare(
		"create table if not exists " +
			"url(id integer primary key autoincrement, short_code text not null unique, original_url text not null, " +
			"created_at datetime not null default (datetime('now', 'localtime')), " +
			"visits integer not null default 0);" +
			"create index if not exists idx_alias on url (short_code);")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fName, err)
	}
	defer func(stmt *sql.Stmt) {
		err := stmt.Close()
		if err != nil {
			log.Log.Error("%s: %w", fName, err)
		}
	}(stmt)
	_, err = stmt.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fName, err)
	}
	return &Repository{database: database}, nil
}

func (s *Repository) AddURL(newURL string) (string, error) {
	const fName = "repositories.sqlite.SaveURL"
	row := s.database.QueryRow("select short_code from url where original_url=?", newURL)
	var alias string
	err := row.Scan(&alias)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "Ошибка при поиске записи", err
	}
	if alias != "" {
		return alias, nil
	}
	alias = "alias" + time.Now().Format("20060102150405")
	_, err = s.database.Exec("insert into url(short_code, original_url) values(?, ?)", alias, newURL)
	if err != nil {
		return "", fmt.Errorf("%s: %w", fName, err)
	}
	return alias, nil
}

func (s *Repository) GetURL(alias string) (string, int, error) {
	const fName = "repositories.sqlite.GetURL"
	var resURL string
	var visits int

	_, err := s.database.Exec("update url set visits = visits + 1 where short_code = ?", alias)
	if err != nil {
		return "", 0, err
	}

	err = s.database.QueryRow("select original_url, visits from url where short_code = ?", alias).Scan(&resURL, &visits)
	if errors.Is(err, sql.ErrNoRows) {
		return "NA", 0, sentinel_errors.ErrURLNotFound
	}
	if err != nil {
		return "", 0, fmt.Errorf("%s: %w", fName, err)
	}

	return resURL, visits, nil
}

func (s *Repository) GetURLs(limit int, offset int) ([]string, []int, error) {
	const fName = "repositories.sqlite.GetURLs"
	rows, err := s.database.Query("select original_url, visits from url limit ? offset ?", limit, offset)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", fName, err)
	}
	defer rows.Close()
	var urls []string
	var visits []int
	var url string
	var visit int
	for rows.Next() {
		err := rows.Scan(&url, &visit)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", fName, err)
		}
		urls = append(urls, url)
		visits = append(visits, visit)
	}
	return urls, visits, nil
}

func (s *Repository) DeleteURL(alias string) error {
	const fName = "repositories.sqlite.DeleteURL"
	_, err := s.database.Exec("delete from url where short_code = ?", alias)
	if err != nil {
		return sentinel_errors.ErrURLDelete
	}
	return nil
}

func (s *Repository) GetStats(alias string) (string, error) {
	const fName = "repositories.sqlite.GetStats"
	var shortCode string
	var originalURL string
	var visits int
	var createdAt time.Time
	err := s.database.QueryRow("select short_code, original_url, visits, created_at from url where short_code = ?",
		alias).Scan(&shortCode, &originalURL, &visits, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return "NA", sentinel_errors.ErrURLNotFound
	}
	getStatsResponseDTO := responses.GetStatsResponseDTO{
		ShortCode: shortCode,
		Url:       originalURL,
		Visits:    visits,
		CreatedAt: createdAt.String(),
	}
	data, err := json.Marshal(&getStatsResponseDTO)
	if err != nil {
		return "", fmt.Errorf("%s: %w", fName, err)
	}
	return string(data), err
}

func (s *Repository) Close() {
	err := s.database.Close()
	if err != nil {
		log.Log.Error("Ошибка закрытия соединения с БД %w", err.Error())
		return
	}
}
