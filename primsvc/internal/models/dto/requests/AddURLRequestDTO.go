package requests

type AddURLRequestDTO struct {
	Url string `json:"url" validate:"required"`
}
