package repositories

type URLRepository interface {
	AddURL(newURL string) (string, error)
	GetURL(alias string) (string, int, error)
	GetURLs(limit int, offset int) ([]string, []int, error)
	DeleteURL(alias string) error
	GetStats(alias string) (string, error)
}
