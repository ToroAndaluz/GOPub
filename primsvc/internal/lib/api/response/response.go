package response

const (
	stOK    = "OK"
	stError = "ERROR"
)

type Response struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}
