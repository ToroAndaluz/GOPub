package responses

type GetStatsResponseDTO struct {
	ShortCode string `json:"short_code"`
	Url       string `json:"url"`
	Visits    int    `json:"visits"`
	CreatedAt string `json:"created_at"`
}
