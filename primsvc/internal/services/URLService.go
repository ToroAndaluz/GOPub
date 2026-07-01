package services

import "primsvc/internal/repositories"

type URLService interface {
	AddNewURL(newURL string) (string, error)
	GetExistingURL(alias string) (string, int, error)
	DeleteExistingURL(alias string) error
}

type URLServiceImpl struct {
	repository repositories.URLRepository
}

func NewURLService(repository repositories.URLRepository) URLService {
	return &URLServiceImpl{repository: repository}
}

func (s *URLServiceImpl) AddNewURL(newURL string) (string, error) {
	return s.repository.AddURL(newURL)
}

func (s *URLServiceImpl) GetExistingURL(alias string) (string, int, error) {
	return s.repository.GetURL(alias)
}

func (s *URLServiceImpl) DeleteExistingURL(alias string) error {
	return s.repository.DeleteURL(alias)
}
