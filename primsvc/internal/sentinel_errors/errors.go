package sentinel_errors

import "errors"

var (
	ErrURLNotFound = errors.New("URL не найден")
	ErrURLDelete   = errors.New("ошибка удаления URL")
)
