package servicemodel

type ErrorResponse struct {
	Message   string `json:"message"`
	ErrorCode int    `json:"error_code"`
}

type SuccessResponse struct {
	Message     string `json:"message"`
	SuccessCode int    `json:"success_code"`
}
