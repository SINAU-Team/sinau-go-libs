package response

// Response is the standard API response envelope.
type Response struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Error   string      `json:"error"`
	Meta    *Meta       `json:"meta,omitempty"`
}
