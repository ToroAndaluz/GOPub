package sqlite

import (
	"errors"
	"fmt"
	"time"

	"database/sql"
	"encoding/json"

	_ "modernc.org/sqlite"

	"primsvc/internal/models/dto/responses"
	"primsvc/internal/repositories"
	"primsvc/internal/sentinel_errors"
)

type URLRepository struct {
	db *sql.DB
}

func NewURLRepository(storagePath string) (repositories.URLRepository, error) {
	const fName = "repositories.sqlite.New"
	db, err := sql.Open("sqlite", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fName, err)
	}
	stmt, err := db.Prepare(
		"create table if not exists " +
			"url(id integer primary key autoincrement, short_code text not null unique, original_url text not null, " +
			"created_at datetime not null default (datetime('now', 'localtime')), " +
			"visits integer not null default 0);" +
			"create index if not exists idx_alias on url (short_code);")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fName, err)
	}

	_, err = stmt.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fName, err)
	}
	return &URLRepository{db: db}, nil
}

func (s *URLRepository) AddURL(newURL string) (string, error) {
	const fName = "repositories.sqlite.SaveURL"
	row := s.db.QueryRow("select short_code from url where original_url=?", newURL)
	var alias string
	err := row.Scan(&alias)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "Ошибка при поиске записи", err
	}
	if alias != "" {
		return alias, nil
	}
	alias = "alias" + time.Now().Format("20060102150405")
	_, err = s.db.Exec("insert into url(short_code, original_url) values(?, ?)", alias, newURL)
	if err != nil {
		return "", fmt.Errorf("%s: %w", fName, err)
	}
	return alias, nil
}

func (s *URLRepository) GetURL(alias string) (string, int, error) {
	const fName = "repositories.sqlite.GetURL"
	var resURL string
	var visits int

	_, err := s.db.Exec("update url set visits = visits + 1 where short_code = ?", alias)
	if err != nil {
		return "", 0, err
	}

	err = s.db.QueryRow("select original_url, visits from url where short_code = ?", alias).Scan(&resURL, &visits)
	if errors.Is(err, sql.ErrNoRows) {
		return "NA", 0, sentinel_errors.ErrURLNotFound
	}
	if err != nil {
		return "", 0, fmt.Errorf("%s: %w", fName, err)
	}

	return resURL, visits, nil
}

func (s *URLRepository) GetURLs(limit int, offset int) ([]string, []int, error) {
	const fName = "repositories.sqlite.GetURLs"
	rows, err := s.db.Query("select original_url, visits from url limit ? offset ?", limit, offset)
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

func (s *URLRepository) DeleteURL(alias string) error {
	const fName = "repositories.sqlite.DeleteURL"
	_, err := s.db.Exec("delete from url where short_code = ?", alias)
	if err != nil {
		return sentinel_errors.ErrURLDelete
	}
	return nil
}

func (s *URLRepository) GetStats(alias string) (string, error) {
	const fName = "repositories.sqlite.GetStats"
	var shortCode string
	var originalURL string
	var visits int
	var createdAt time.Time
	err := s.db.QueryRow("select short_code, original_url, visits, created_at from url where short_code = ?",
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
