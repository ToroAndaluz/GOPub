package responses

type GetURLResponseDTO struct {
	URL    string `json:"url"`
	Visits int    `json:"visits"`
}
