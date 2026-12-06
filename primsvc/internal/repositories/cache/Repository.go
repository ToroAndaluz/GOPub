package cache

type Repository interface {
	GetCache(key string) (string, error)
	SetCache(key string, value string) error
	DeleteCache(key string) error
	Close()
}
