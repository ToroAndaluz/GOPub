package services

import (
	"errors"
	"sync"

	"github.com/redis/go-redis/v9"

	"primsvc/internal/repositories"
	"primsvc/internal/repositories/cache"
)

type URLService interface {
	AddNewURL(newURL string) (string, error)
	GetExistingURL(alias string) (string, int, error)
	GetURLs(limit int, offset int) ([]string, []int, error)
	DeleteExistingURL(alias string) error
	GetStats(alias string) (string, error)
}

type URLServiceImpl struct {
	dbRepository    repositories.URLRepository
	cacheRepository *cache.Repository
}

// Мьютекс для синхронизации операций
var svcMutex sync.Mutex

func NewURLService(dbRepository repositories.URLRepository, cacheRepository *cache.Repository) URLService {
	return &URLServiceImpl{dbRepository: dbRepository, cacheRepository: cacheRepository}
}

func (s *URLServiceImpl) AddNewURL(newURL string) (string, error) {
	svcMutex.Lock()
	defer svcMutex.Unlock()

	// Нет смысла кэшировать, поскольку при каждом запросе будет обновляться поле visits в БД
	url, err := s.dbRepository.AddURL(newURL)
	if err != nil {
		return "", err
	}
	return url, err
}

func (s *URLServiceImpl) GetExistingURL(alias string) (string, int, error) {
	svcMutex.Lock()
	defer svcMutex.Unlock()

	// Нет смысла кэшировать, поскольку при каждом запросе будет обновляться поле visits в БД
	return s.dbRepository.GetURL(alias)
}

func (s *URLServiceImpl) GetURLs(limit int, offset int) ([]string, []int, error) {
	svcMutex.Lock()
	defer svcMutex.Unlock()

	urls, visits, err := s.dbRepository.GetURLs(limit, offset)
	if err != nil {
		return nil, nil, err
	}
	return urls, visits, nil
}

func (s *URLServiceImpl) DeleteExistingURL(alias string) error {
	svcMutex.Lock()
	defer svcMutex.Unlock()

	// Удаляем статистические данные из кэша
	err := s.cacheRepository.DeleteCache(alias)
	if err != nil {
		return err
	}

	// Удаляем ссылку из БД
	return s.dbRepository.DeleteURL(alias)
}

func (s *URLServiceImpl) GetStats(alias string) (string, error) {
	svcMutex.Lock()
	defer svcMutex.Unlock()

	// Читаем статистику из кэша
	data, err := s.cacheRepository.GetCache(alias)

	// Если в кэше пусто, то читаем из БД, сохраняем кэш и возвращаем данные
	if errors.Is(redis.Nil, err) {
		data, err = s.dbRepository.GetStats(alias)
		if err != nil {
			return "", err
		}
		err = s.cacheRepository.SetCache(alias, data)
		if err != nil {
			return "", err
		}
	}
	return data, nil
}
